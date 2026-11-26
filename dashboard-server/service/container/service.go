package container

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os/exec"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"

	"app/dao/model"
	"app/service/setting"
	"app/service/store"
	"app/service/token"
)

var (
	ErrLimitReached = errors.New("容器数量已达上限")
	ErrNotUnlocked  = errors.New("basic 未通关，advanced 未解锁")
	ErrUnavailable  = errors.New("容器不可用")
	ErrCreating     = errors.New("容器创建中，请稍候")
)

type Service struct {
	st       *store.Store
	set      *setting.Manager
	timeout  time.Duration
	allocMu  sync.Mutex
	userMu   sync.Map // map[int64]*sync.Mutex
	createCh chan struct{}
}

func New(st *store.Store, set *setting.Manager, timeout time.Duration) *Service {
	if timeout <= 0 {
		timeout = 45 * time.Second
	}
	return &Service{
		st:       st,
		set:      set,
		timeout:  timeout,
		createCh: make(chan struct{}, 5),
	}
}

func (s *Service) Ensure(ctx context.Context, userID int64, tier string) (*model.Container, error) {
	if c, err := s.st.FindContainerByUserTier(userID, tier); err != nil {
		return nil, err
	} else if c != nil {
		switch c.Status {
		case model.ContainerRunning:
			return c, nil
		case model.ContainerStopped:
			if err := s.docker(ctx, "start", c.DockerName); err != nil {
				return nil, fmt.Errorf("%w: start: %v", ErrUnavailable, err)
			}
			_ = s.st.UpdateContainerFields(c.ID, map[string]any{"status": model.ContainerRunning})
			c.Status = model.ContainerRunning
			return c, nil
		case model.ContainerCreating, model.ContainerResetting:
			return s.waitRunning(ctx, userID, tier)
		default:
			return nil, fmt.Errorf("%w: status=%s", ErrUnavailable, c.Status)
		}
	}

	lock := s.userLock(userID)
	lock.Lock()
	defer lock.Unlock()

	// 双检
	if c, err := s.st.FindContainerByUserTier(userID, tier); err != nil {
		return nil, err
	} else if c != nil {
		return c, nil
	}

	vals := s.set.Snapshot()
	s.allocMu.Lock()
	total, err := s.st.CountActive()
	if err != nil {
		s.allocMu.Unlock()
		return nil, err
	}
	tierCount, err := s.st.CountActiveByTier(tier)
	if err != nil {
		s.allocMu.Unlock()
		return nil, err
	}
	if vals.MaxTotal > 0 && total >= int64(vals.MaxTotal) {
		s.allocMu.Unlock()
		return nil, ErrLimitReached
	}
	if tier == model.TierBasic && vals.MaxBasic > 0 && tierCount >= int64(vals.MaxBasic) {
		s.allocMu.Unlock()
		return nil, ErrLimitReached
	}
	if tier == model.TierAdvanced && vals.MaxAdvanced > 0 && tierCount >= int64(vals.MaxAdvanced) {
		s.allocMu.Unlock()
		return nil, ErrLimitReached
	}

	containerID := uuid.NewString()
	tok := token.New()
	row := &model.Container{
		ContainerID: containerID,
		DockerName:  dockerName(tier, userID),
		Tier:        tier,
		UserID:      userID,
		Status:      model.ContainerCreating,
		TokenHash:   token.Hash(tok),
		CPUs:        vals.CPUs,
		MemoryMB:    vals.MemoryMB,
		PidsLimit:   vals.PidsLimit,
	}
	if err := s.st.CreateContainer(row); err != nil {
		s.allocMu.Unlock()
		return nil, err
	}
	s.allocMu.Unlock()

	s.createCh <- struct{}{}
	defer func() { <-s.createCh }()

	runCtx, cancel := context.WithTimeout(ctx, s.timeout)
	defer cancel()

	image := vals.ImageBasic
	if tier == model.TierAdvanced {
		image = vals.ImageAdvanced
	}
	gw := s.hostGateway(runCtx, vals)
	args := []string{
		"run", "-d",
		"--name", row.DockerName,
		"--label", "exam.managed=true",
		"--label", "exam.tier=" + tier,
		"--label", "exam.user_id=" + strconv.FormatInt(userID, 10),
		"--network", vals.Network,
		"--add-host", "host.docker.internal:" + gw,
		"--cpus", strconv.FormatFloat(vals.CPUs, 'f', 2, 64),
		"--memory", strconv.Itoa(vals.MemoryMB) + "m",
		"--pids-limit", strconv.Itoa(vals.PidsLimit),
		"-e", "CONTAINER_ID=" + containerID,
		"-e", "CONTAINER_TOKEN=" + tok,
		"-e", "EXAM_API_URL=" + vals.APIURL,
		"-e", "EXAM_TIER=" + tier,
		image,
	}
	if _, err := s.dockerOutput(runCtx, args...); err != nil {
		_ = s.docker(context.Background(), "rm", "-f", row.DockerName)
		_ = s.st.UpdateContainerFields(row.ID, map[string]any{"status": model.ContainerError, "last_error": err.Error()})
		return nil, fmt.Errorf("%w: run: %v", ErrUnavailable, err)
	}

	if err := s.waitReady(runCtx, row.DockerName); err != nil {
		_ = s.docker(context.Background(), "rm", "-f", row.DockerName)
		_ = s.st.UpdateContainerFields(row.ID, map[string]any{"status": model.ContainerError, "last_error": err.Error()})
		return nil, fmt.Errorf("%w: ready: %v", ErrUnavailable, err)
	}

	dockerID, _ := s.dockerOutput(runCtx, "inspect", "--format", "{{.Id}}", row.DockerName)
	row.DockerID = strings.TrimSpace(dockerID)
	row.Status = model.ContainerRunning
	if err := s.st.SaveContainer(row); err != nil {
		return nil, err
	}
	return row, nil
}

func (s *Service) waitRunning(ctx context.Context, userID int64, tier string) (*model.Container, error) {
	deadline := time.Now().Add(35 * time.Second)
	for time.Now().Before(deadline) {
		c, err := s.st.FindContainerByUserTier(userID, tier)
		if err != nil {
			return nil, err
		}
		if c != nil {
			switch c.Status {
			case model.ContainerRunning:
				return c, nil
			case model.ContainerError:
				return nil, ErrUnavailable
			}
		}
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(500 * time.Millisecond):
		}
	}
	return nil, ErrCreating
}

func (s *Service) waitReady(ctx context.Context, name string) error {
	ticker := time.NewTicker(300 * time.Millisecond)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
			if _, err := s.dockerOutput(ctx, "exec", name, "test", "-f", "/etc/.ready"); err == nil {
				return nil
			}
		}
	}
}

func (s *Service) Reset(ctx context.Context, id int64) (*model.Container, error) {
	c, err := s.st.FindContainerByID(id)
	if err != nil {
		return nil, err
	}
	if c == nil {
		return nil, ErrUnavailable
	}
	lock := s.userLock(c.UserID)
	lock.Lock()
	defer lock.Unlock()

	_ = s.st.UpdateContainerFields(c.ID, map[string]any{"status": model.ContainerResetting})
	_ = s.docker(context.Background(), "rm", "-f", c.DockerName)

	tok := token.New()
	c.TokenHash = token.Hash(tok)
	c.Status = model.ContainerCreating
	c.LastError = ""
	if err := s.st.SaveContainer(c); err != nil {
		return nil, err
	}
	vals := s.set.Snapshot()
	image := vals.ImageBasic
	if c.Tier == model.TierAdvanced {
		image = vals.ImageAdvanced
	}
	runCtx, cancel := context.WithTimeout(ctx, s.timeout)
	defer cancel()
	gw := s.hostGateway(runCtx, vals)
	args := []string{
		"run", "-d",
		"--name", c.DockerName,
		"--label", "exam.managed=true",
		"--label", "exam.tier=" + c.Tier,
		"--label", "exam.user_id=" + strconv.FormatInt(c.UserID, 10),
		"--network", vals.Network,
		"--add-host", "host.docker.internal:" + gw,
		"--cpus", strconv.FormatFloat(vals.CPUs, 'f', 2, 64),
		"--memory", strconv.Itoa(vals.MemoryMB) + "m",
		"--pids-limit", strconv.Itoa(vals.PidsLimit),
		"-e", "CONTAINER_ID=" + c.ContainerID,
		"-e", "CONTAINER_TOKEN=" + tok,
		"-e", "EXAM_API_URL=" + vals.APIURL,
		"-e", "EXAM_TIER=" + c.Tier,
		image,
	}
	if _, err := s.dockerOutput(runCtx, args...); err != nil {
		_ = s.st.UpdateContainerFields(c.ID, map[string]any{"status": model.ContainerError, "last_error": err.Error()})
		return nil, err
	}
	if err := s.waitReady(runCtx, c.DockerName); err != nil {
		_ = s.docker(context.Background(), "rm", "-f", c.DockerName)
		_ = s.st.UpdateContainerFields(c.ID, map[string]any{"status": model.ContainerError, "last_error": err.Error()})
		return nil, err
	}
	dockerID, _ := s.dockerOutput(runCtx, "inspect", "--format", "{{.Id}}", c.DockerName)
	c.DockerID = strings.TrimSpace(dockerID)
	c.Status = model.ContainerRunning
	if err := s.st.SaveContainer(c); err != nil {
		return nil, err
	}
	return c, nil
}

func (s *Service) Start(ctx context.Context, id int64) error {
	c, err := s.st.FindContainerByID(id)
	if err != nil || c == nil {
		return ErrUnavailable
	}
	if err := s.docker(ctx, "start", c.DockerName); err != nil {
		return err
	}
	return s.st.UpdateContainerFields(c.ID, map[string]any{"status": model.ContainerRunning})
}

func (s *Service) Stop(ctx context.Context, id int64) error {
	c, err := s.st.FindContainerByID(id)
	if err != nil || c == nil {
		return ErrUnavailable
	}
	if err := s.docker(ctx, "stop", c.DockerName); err != nil {
		return err
	}
	return s.st.UpdateContainerFields(c.ID, map[string]any{"status": model.ContainerStopped})
}

func (s *Service) Remove(ctx context.Context, id int64) error {
	c, err := s.st.FindContainerByID(id)
	if err != nil || c == nil {
		return ErrUnavailable
	}
	_ = s.docker(ctx, "rm", "-f", c.DockerName)
	return s.st.DB.Delete(&model.Container{}, c.ID).Error
}

func (s *Service) ApplyRunningLimits(ctx context.Context, v setting.Values) error {
	rows, err := s.st.ListContainers()
	if err != nil {
		return err
	}
	for _, c := range rows {
		if c.Status != model.ContainerRunning {
			continue
		}
		if _, err := s.dockerOutput(ctx, "update",
			"--cpus", strconv.FormatFloat(v.CPUs, 'f', 2, 64),
			"--memory", strconv.Itoa(v.MemoryMB)+"m",
			"--pids-limit", strconv.Itoa(v.PidsLimit),
			c.DockerName); err != nil {
			return err
		}
		_ = s.st.UpdateContainerFields(c.ID, map[string]any{
			"cpus": v.CPUs, "memory_mb": v.MemoryMB, "pids_limit": v.PidsLimit,
		})
	}
	return nil
}

func (s *Service) docker(ctx context.Context, args ...string) error {
	_, err := s.dockerOutput(ctx, args...)
	return err
}

func (s *Service) dockerOutput(ctx context.Context, args ...string) (string, error) {
	cmd := exec.CommandContext(ctx, "docker", args...)
	var out bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &out
	err := cmd.Run()
	return out.String(), err
}

func (s *Service) userLock(userID int64) *sync.Mutex {
	v, _ := s.userMu.LoadOrStore(userID, &sync.Mutex{})
	return v.(*sync.Mutex)
}

func dockerName(tier string, userID int64) string {
	return "exam-" + tier + "-u" + strconv.FormatInt(userID, 10)
}

func (s *Service) hostGateway(ctx context.Context, vals setting.Values) string {
	if vals.HostGateway != "" {
		return vals.HostGateway
	}
	out, err := s.dockerOutput(ctx, "network", "inspect", vals.Network, "--format", "{{(index .IPAM.Config 0).Gateway}}")
	if err == nil {
		if gw := strings.TrimSpace(out); gw != "" && gw != "<no value>" {
			return gw
		}
	}
	return "host-gateway"
}
