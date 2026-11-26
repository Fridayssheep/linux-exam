package judge

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strconv"
	"time"

	"app/service/problem"
)

var (
	ErrTimeout     = errors.New("判题超时")
	ErrUnavailable = errors.New("判题服务繁忙")
)

type Result struct {
	ExitCode int
	Output   string
}

type Service struct {
	timeout     time.Duration
	outputLimit int
	sem         chan struct{}
}

func New(timeout time.Duration, maxConcurrency, outputLimit int) *Service {
	if timeout <= 0 {
		timeout = 10 * time.Second
	}
	if maxConcurrency <= 0 {
		maxConcurrency = 10
	}
	if outputLimit <= 0 {
		outputLimit = 64 * 1024
	}
	return &Service{timeout: timeout, outputLimit: outputLimit, sem: make(chan struct{}, maxConcurrency)}
}

// Run 在宿主机 Docker 层执行题目 verify.sh，脚本通过 stdin 进入容器，不落盘。
func (s *Service) Run(ctx context.Context, containerName string, p *problem.Problem) (Result, error) {
	select {
	case s.sem <- struct{}{}:
		defer func() { <-s.sem }()
	case <-ctx.Done():
		return Result{}, ctx.Err()
	default:
		return Result{}, ErrUnavailable
	}

	f, err := os.Open(p.ScriptPath)
	if err != nil {
		return Result{}, err
	}
	defer f.Close()

	timeout := p.Timeout
	if timeout <= 0 {
		timeout = s.timeout
	}
	sec := int(timeout.Seconds())
	if sec < 1 {
		sec = 1
	}

	runCtx, cancel := context.WithTimeout(ctx, timeout+2*time.Second)
	defer cancel()

	args := []string{
		"exec", "-i",
		"--user", "root",
		"-w", "/",
		"-e", "PATH=/usr/local/sbin:/usr/local/bin:/usr/sbin:/usr/bin:/sbin:/bin",
		"-e", "HOME=/root",
		"-e", "LANG=C.UTF-8",
		containerName,
		"timeout", "-k", "1", strconv.Itoa(sec),
		"bash", "--noprofile", "--norc", "-s",
	}
	cmd := exec.CommandContext(runCtx, "docker", args...)
	cmd.Stdin = f
	buf := &limitedBuffer{limit: s.outputLimit}
	cmd.Stdout = buf
	cmd.Stderr = buf
	err = cmd.Run()

	if runCtx.Err() == context.DeadlineExceeded {
		return Result{ExitCode: 124, Output: buf.String()}, ErrTimeout
	}
	if err == nil {
		return Result{ExitCode: 0, Output: buf.String()}, nil
	}
	var ee *exec.ExitError
	if errors.As(err, &ee) {
		code := ee.ExitCode()
		if code == 124 || code == 137 {
			return Result{ExitCode: code, Output: buf.String()}, ErrTimeout
		}
		return Result{ExitCode: code, Output: buf.String()}, nil
	}
	return Result{}, fmt.Errorf("执行 verify 失败: %w", err)
}

type limitedBuffer struct {
	buf   bytes.Buffer
	limit int
}

func (b *limitedBuffer) Write(p []byte) (int, error) {
	remain := b.limit - b.buf.Len()
	if remain <= 0 {
		return len(p), nil
	}
	if len(p) > remain {
		_, _ = b.buf.Write(p[:remain])
		return len(p), nil
	}
	_, _ = b.buf.Write(p)
	return len(p), nil
}

func (b *limitedBuffer) String() string {
	return b.buf.String()
}

var _ io.Writer = (*limitedBuffer)(nil)
