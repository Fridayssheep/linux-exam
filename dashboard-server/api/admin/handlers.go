package admin

import (
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/zjutjh/mygo/foundation/reply"
	"github.com/zjutjh/mygo/nlog"

	"app/api/shared"
	"app/comm"
	"app/dao/model"
	"app/service/app"
	"app/service/auth"
	"app/service/progress"
	"app/service/setting"
)

type ContainerView struct {
	ID          int64   `json:"id"`
	ContainerID string  `json:"container_id"`
	DockerName  string  `json:"docker_name"`
	Tier        string  `json:"tier"`
	UserID      int64   `json:"user_id"`
	Username    string  `json:"username"`
	Status      string  `json:"status"`
	CPUs        float64 `json:"cpus"`
	MemoryMB    int     `json:"memory_mb"`
	PidsLimit   int     `json:"pids_limit"`
	LastError   string  `json:"last_error"`
}

func GetSettingsHandler() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		if !shared.AdminAuth(ctx) {
			return
		}
		reply.Success(ctx, app.Pick().Settings.Snapshot())
	}
}

type updateSettingsReq struct {
	CPUs          *float64 `json:"cpus"`
	MemoryMB      *int     `json:"memory_mb"`
	PidsLimit     *int     `json:"pids_limit"`
	MaxTotal      *int     `json:"max_total"`
	MaxBasic      *int     `json:"max_basic"`
	MaxAdvanced   *int     `json:"max_advanced"`
	ImageBasic    *string  `json:"image_basic"`
	ImageAdvanced *string  `json:"image_advanced"`
	Network       *string  `json:"network"`
	APIURL        *string  `json:"api_url"`
	ApplyRunning  bool     `json:"apply_running"`
}

func UpdateSettingsHandler() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		if !shared.AdminAuth(ctx) {
			return
		}
		var req updateSettingsReq
		if !shared.Bind(ctx, &req) {
			return
		}
		cur := app.Pick().Settings.Snapshot()
		kv := map[string]string{}
		if req.CPUs != nil {
			if *req.CPUs <= 0 {
				shared.BadRequest(ctx)
				return
			}
			cur.CPUs = *req.CPUs
			kv[setting.KeyCPUs] = strconv.FormatFloat(*req.CPUs, 'f', 2, 64)
		}
		if req.MemoryMB != nil {
			if *req.MemoryMB < 64 {
				shared.BadRequest(ctx)
				return
			}
			cur.MemoryMB = *req.MemoryMB
			kv[setting.KeyMemoryMB] = strconv.Itoa(*req.MemoryMB)
		}
		if req.PidsLimit != nil {
			if *req.PidsLimit < 16 {
				shared.BadRequest(ctx)
				return
			}
			cur.PidsLimit = *req.PidsLimit
			kv[setting.KeyPidsLimit] = strconv.Itoa(*req.PidsLimit)
		}
		if req.MaxTotal != nil {
			cur.MaxTotal = *req.MaxTotal
			kv[setting.KeyMaxTotal] = strconv.Itoa(*req.MaxTotal)
		}
		if req.MaxBasic != nil {
			cur.MaxBasic = *req.MaxBasic
			kv[setting.KeyMaxBasic] = strconv.Itoa(*req.MaxBasic)
		}
		if req.MaxAdvanced != nil {
			cur.MaxAdvanced = *req.MaxAdvanced
			kv[setting.KeyMaxAdvanced] = strconv.Itoa(*req.MaxAdvanced)
		}
		if req.ImageBasic != nil {
			cur.ImageBasic = *req.ImageBasic
			kv[setting.KeyImageBasic] = *req.ImageBasic
		}
		if req.ImageAdvanced != nil {
			cur.ImageAdvanced = *req.ImageAdvanced
			kv[setting.KeyImageAdvanced] = *req.ImageAdvanced
		}
		if req.Network != nil {
			cur.Network = *req.Network
			kv[setting.KeyNetwork] = *req.Network
		}
		if req.APIURL != nil {
			cur.APIURL = *req.APIURL
			kv[setting.KeyAPIURL] = *req.APIURL
		}
		vals, err := app.Pick().Settings.Update(kv)
		if err != nil {
			reply.Fail(ctx, comm.CodeDatabaseError)
			return
		}
		if req.ApplyRunning {
			if err := app.Pick().Containers.ApplyRunningLimits(ctx.Request.Context(), vals); err != nil {
				nlog.Pick().WithContext(ctx).WithError(err).Error("apply running limits failed")
				reply.Fail(ctx, comm.CodeContainerUnavailable)
				return
			}
		}
		reply.Success(ctx, vals)
	}
}

func ContainersHandler() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		if !shared.AdminAuth(ctx) {
			return
		}
		rows, err := app.Pick().Store.ListContainers()
		if err != nil {
			reply.Fail(ctx, comm.CodeDatabaseError)
			return
		}
		users, _ := app.Pick().Store.ListUsers()
		names := make(map[int64]string, len(users))
		for _, u := range users {
			names[u.ID] = u.Username
		}
		out := make([]ContainerView, 0, len(rows))
		for _, c := range rows {
			out = append(out, ContainerView{
				ID: c.ID, ContainerID: c.ContainerID, DockerName: c.DockerName,
				Tier: c.Tier, UserID: c.UserID, Username: names[c.UserID],
				Status: c.Status, CPUs: c.CPUs, MemoryMB: c.MemoryMB, PidsLimit: c.PidsLimit,
				LastError: c.LastError,
			})
		}
		reply.Success(ctx, out)
	}
}

func ResetContainerHandler() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		if !shared.AdminAuth(ctx) {
			return
		}
		id, _ := strconv.ParseInt(ctx.Param("id"), 10, 64)
		c, err := app.Pick().Containers.Reset(ctx.Request.Context(), id)
		if err != nil {
			reply.Fail(ctx, comm.CodeContainerUnavailable)
			return
		}
		reply.Success(ctx, gin.H{"id": c.ID, "status": c.Status})
	}
}

func StartContainerHandler() gin.HandlerFunc {
	return lifecycle(func(ctx *gin.Context, id int64) error {
		return app.Pick().Containers.Start(ctx.Request.Context(), id)
	})
}

func StopContainerHandler() gin.HandlerFunc {
	return lifecycle(func(ctx *gin.Context, id int64) error {
		return app.Pick().Containers.Stop(ctx.Request.Context(), id)
	})
}

func RemoveContainerHandler() gin.HandlerFunc {
	return lifecycle(func(ctx *gin.Context, id int64) error {
		return app.Pick().Containers.Remove(ctx.Request.Context(), id)
	})
}

func lifecycle(fn func(*gin.Context, int64) error) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		if !shared.AdminAuth(ctx) {
			return
		}
		id, _ := strconv.ParseInt(ctx.Param("id"), 10, 64)
		if err := fn(ctx, id); err != nil {
			reply.Fail(ctx, comm.CodeContainerUnavailable)
			return
		}
		reply.Success(ctx, gin.H{"ok": true})
	}
}

func CleanupHandler() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		if !shared.AdminAuth(ctx) {
			return
		}
		rows, err := app.Pick().Store.ListContainers()
		if err != nil {
			reply.Fail(ctx, comm.CodeDatabaseError)
			return
		}
		for _, c := range rows {
			_ = app.Pick().Containers.Remove(ctx.Request.Context(), c.ID)
		}
		reply.Success(ctx, gin.H{"removed": len(rows)})
	}
}

type participantView struct {
	UserID         int64  `json:"user_id"`
	Username       string `json:"username"`
	BasicScore     int    `json:"basic_score"`
	AdvancedScore  int    `json:"advanced_score"`
	TotalScore     int    `json:"total_score"`
	BasicCompleted bool   `json:"basic_completed"`
}

func ParticipantsHandler() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		if !shared.AdminAuth(ctx) {
			return
		}
		a := app.Pick()
		users, err := a.Store.ListUsers()
		if err != nil {
			reply.Fail(ctx, comm.CodeDatabaseError)
			return
		}
		out := make([]participantView, 0, len(users))
		for _, u := range users {
			solved, _ := progress.SolvedMap(a.Store, u.ID)
			out = append(out, participantView{
				UserID: u.ID, Username: u.Username,
				BasicScore:     progress.ScoreByTier(a.Problems, solved, model.TierBasic),
				AdvancedScore:  progress.ScoreByTier(a.Problems, solved, model.TierAdvanced),
				TotalScore:     progress.Score(a.Problems, solved),
				BasicCompleted: progress.BasicCompleted(a.Problems, solved),
			})
		}
		reply.Success(ctx, out)
	}
}

type resetPassReq struct {
	Username string `json:"username"`
	Passcode string `json:"passcode"`
}

func ResetPasscodeHandler() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		if !shared.AdminAuth(ctx) {
			return
		}
		var req resetPassReq
		if !shared.Bind(ctx, &req) {
			return
		}
		u, err := app.Pick().Store.FindUserByUsername(req.Username)
		if err != nil {
			reply.Fail(ctx, comm.CodeDatabaseError)
			return
		}
		if u == nil {
			reply.Fail(ctx, comm.CodeDataNotFound)
			return
		}
		hash, err := auth.HashPasscode(req.Passcode)
		if err != nil {
			reply.Fail(ctx, comm.CodePasscodeInvalid)
			return
		}
		if err := app.Pick().Store.UpdatePasscode(u.ID, hash); err != nil {
			reply.Fail(ctx, comm.CodeDatabaseError)
			return
		}
		reply.Success(ctx, gin.H{"ok": true})
	}
}

func UnlockUserHandler() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		if !shared.AdminAuth(ctx) {
			return
		}
		var req struct {
			Username string `json:"username"`
		}
		if !shared.Bind(ctx, &req) {
			return
		}
		app.Pick().FailGuard.UnlockPrefix(req.Username + "|")
		reply.Success(ctx, gin.H{"ok": true})
	}
}

func StatsHandler() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		if !shared.AdminAuth(ctx) {
			return
		}
		a := app.Pick()
		total, _ := a.Store.CountActive()
		basic, _ := a.Store.CountActiveByTier(model.TierBasic)
		adv, _ := a.Store.CountActiveByTier(model.TierAdvanced)
		reply.Success(ctx, gin.H{
			"active_total": total, "active_basic": basic, "active_advanced": adv,
			"settings": a.Settings.Snapshot(),
		})
	}
}
