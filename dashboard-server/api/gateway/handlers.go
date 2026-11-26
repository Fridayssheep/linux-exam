package gateway

import (
	"errors"
	"net/http"
	"regexp"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/zjutjh/mygo/foundation/reply"
	"github.com/zjutjh/mygo/nlog"
	"gorm.io/gorm"

	"app/api/shared"
	"app/comm"
	"app/dao/model"
	"app/service/app"
	"app/service/auth"
	"app/service/container"
	"app/service/progress"
)

var usernameRe = regexp.MustCompile(`^[A-Za-z0-9_-]{3,20}$`)

type ContainerView struct {
	ID          int64  `json:"id"`
	ContainerID string `json:"container_id"`
	DockerName  string `json:"docker_name"`
	Tier        string `json:"tier"`
	Status      string `json:"status"`
}

func view(c *model.Container) ContainerView {
	return ContainerView{ID: c.ID, ContainerID: c.ContainerID, DockerName: c.DockerName, Tier: c.Tier, Status: c.Status}
}

type lookupReq struct {
	Username string `json:"username"`
}

func LookupHandler() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		if !shared.GatewayAuth(ctx) {
			return
		}
		var req lookupReq
		if !shared.Bind(ctx, &req) {
			return
		}
		u, err := app.Pick().Store.FindUserByUsername(strings.TrimSpace(req.Username))
		if err != nil {
			reply.Fail(ctx, comm.CodeDatabaseError)
			return
		}
		reply.Success(ctx, gin.H{"exists": u != nil})
	}
}

type registerReq struct {
	Username string `json:"username"`
	Passcode string `json:"passcode"`
}

func RegisterHandler() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		if !shared.GatewayAuth(ctx) {
			return
		}
		var req registerReq
		if !shared.Bind(ctx, &req) {
			return
		}
		req.Username = strings.TrimSpace(req.Username)
		if !usernameRe.MatchString(req.Username) {
			reply.Fail(ctx, comm.CodeParameterInvalid)
			return
		}
		if err := auth.ValidatePasscode(req.Passcode); err != nil {
			reply.Fail(ctx, comm.CodePasscodeInvalid)
			return
		}
		hash, err := auth.HashPasscode(req.Passcode)
		if err != nil {
			reply.Fail(ctx, comm.CodeUnknownError)
			return
		}
		u := &model.User{Username: req.Username, PasscodeHash: hash}
		if err := app.Pick().Store.CreateUser(u); err != nil {
			if errors.Is(err, gorm.ErrDuplicatedKey) || strings.Contains(strings.ToLower(err.Error()), "duplicate") {
				reply.Fail(ctx, comm.CodeUserExist)
				return
			}
			reply.Fail(ctx, comm.CodeDatabaseError)
			return
		}
		reply.Success(ctx, gin.H{"user_id": u.ID, "username": u.Username})
	}
}

type loginReq struct {
	Username string `json:"username"`
	Passcode string `json:"passcode"`
	IP       string `json:"ip"`
}

type loginResp struct {
	UserID           int64           `json:"user_id"`
	Username         string          `json:"username"`
	TotalScore       int             `json:"total_score"`
	BasicScore       int             `json:"basic_score"`
	AdvancedScore    int             `json:"advanced_score"`
	BasicCompleted   bool            `json:"basic_completed"`
	AdvancedUnlocked bool            `json:"advanced_unlocked"`
	Containers       []ContainerView `json:"containers"`
}

func LoginHandler() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		if !shared.GatewayAuth(ctx) {
			return
		}
		var req loginReq
		if !shared.Bind(ctx, &req) {
			return
		}
		req.Username = strings.TrimSpace(req.Username)
		key := req.Username + "|" + req.IP
		fg := app.Pick().FailGuard
		if ok, left := fg.Check(key); !ok {
			_ = left
			reply.Fail(ctx, comm.CodeAccountLocked)
			return
		}
		u, err := app.Pick().Store.FindUserByUsername(req.Username)
		if err != nil {
			reply.Fail(ctx, comm.CodeDatabaseError)
			return
		}
		if u == nil || !auth.CheckPasscode(u.PasscodeHash, req.Passcode) {
			fg.Fail(key)
			reply.Fail(ctx, comm.CodeAuthFailed)
			return
		}
		fg.Success(key)

		a := app.Pick()
		solved, err := progress.SolvedMap(a.Store, u.ID)
		if err != nil {
			reply.Fail(ctx, comm.CodeDatabaseError)
			return
		}
		basicDone := progress.BasicCompleted(a.Problems, solved)
		cs, err := a.Store.ListContainersByUser(u.ID)
		if err != nil {
			reply.Fail(ctx, comm.CodeDatabaseError)
			return
		}
		views := make([]ContainerView, 0, len(cs))
		for _, c := range cs {
			views = append(views, view(&c))
		}
		reply.Success(ctx, loginResp{
			UserID:           u.ID,
			Username:         u.Username,
			TotalScore:       progress.Score(a.Problems, solved),
			BasicScore:       progress.ScoreByTier(a.Problems, solved, "basic"),
			AdvancedScore:    progress.ScoreByTier(a.Problems, solved, "advanced"),
			BasicCompleted:   basicDone,
			AdvancedUnlocked: basicDone,
			Containers:       views,
		})
	}
}

type ensureReq struct {
	UserID int64  `json:"user_id"`
	Tier   string `json:"tier"`
}

func EnsureHandler() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		if !shared.GatewayAuth(ctx) {
			return
		}
		var req ensureReq
		if !shared.Bind(ctx, &req) {
			return
		}
		if req.Tier != model.TierBasic && req.Tier != model.TierAdvanced {
			reply.Fail(ctx, comm.CodeParameterInvalid)
			return
		}
		a := app.Pick()
		if req.Tier == model.TierAdvanced {
			solved, err := progress.SolvedMap(a.Store, req.UserID)
			if err != nil {
				reply.Fail(ctx, comm.CodeDatabaseError)
				return
			}
			if !progress.BasicCompleted(a.Problems, solved) {
				reply.Fail(ctx, comm.CodeAdvancedLocked)
				return
			}
		}
		c, err := a.Containers.Ensure(ctx.Request.Context(), req.UserID, req.Tier)
		if err != nil {
			switch {
			case errors.Is(err, container.ErrLimitReached):
				reply.Fail(ctx, comm.CodeContainerLimit)
			case errors.Is(err, container.ErrCreating):
				reply.Fail(ctx, comm.CodeContainerCreating)
			case errors.Is(err, container.ErrUnavailable):
				reply.Fail(ctx, comm.CodeContainerUnavailable)
			default:
				nlog.Pick().WithContext(ctx).WithError(err).Error("ensure container failed")
				reply.Fail(ctx, comm.CodeContainerUnavailable)
			}
			return
		}
		reply.Success(ctx, view(c))
	}
}

func ContainersHandler() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		if !shared.GatewayAuth(ctx) {
			return
		}
		var req struct {
			UserID int64 `form:"user_id" json:"user_id"`
		}
		if err := ctx.ShouldBindQuery(&req); err != nil || req.UserID <= 0 {
			shared.BadRequest(ctx)
			return
		}
		cs, err := app.Pick().Store.ListContainersByUser(req.UserID)
		if err != nil {
			reply.Fail(ctx, comm.CodeDatabaseError)
			return
		}
		out := make([]ContainerView, 0, len(cs))
		for _, c := range cs {
			out = append(out, view(&c))
		}
		reply.Success(ctx, out)
	}
}

func SessionHandler() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		if !shared.GatewayAuth(ctx) {
			return
		}
		var req map[string]any
		if !shared.Bind(ctx, &req) {
			return
		}
		nlog.Pick().WithContext(ctx).Infof("gateway session: %v", req)
		ctx.Status(http.StatusNoContent)
	}
}
