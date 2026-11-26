package user

import (
	"errors"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/zjutjh/mygo/foundation/reply"
	"github.com/zjutjh/mygo/nlog"
	"gorm.io/gorm"

	"app/api/shared"
	"app/comm"
	"app/dao/model"
	"app/service/app"
	"app/service/judge"
	"app/service/progress"
)

type verifyReq struct {
	Token     string `json:"token"`
	ProblemID int64  `json:"problem_id"`
}

type verifyResp struct {
	Correct bool   `json:"correct"`
	Score   int    `json:"score"`
	Message string `json:"message"`
	Output  string `json:"output,omitempty"`
}

func VerifyHandler() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		var req verifyReq
		if !shared.Bind(ctx, &req) {
			return
		}
		a := app.Pick()
		c, ok := shared.ContainerByToken(ctx, req.Token)
		if !ok {
			return
		}
		u, err := a.Store.FindUserByID(c.UserID)
		if err != nil || u == nil {
			reply.Fail(ctx, comm.CodeContainerNotRegistered)
			return
		}
		p, ok := a.Problems.Get(req.ProblemID)
		if !ok {
			reply.Fail(ctx, comm.CodeProblemNotFound)
			return
		}
		if p.Tier != c.Tier {
			reply.Fail(ctx, comm.CodeTierMismatch)
			return
		}
		if p.Tier == model.TierAdvanced {
			solved, err := progress.SolvedMap(a.Store, u.ID)
			if err != nil {
				reply.Fail(ctx, comm.CodeDatabaseError)
				return
			}
			if !progress.BasicCompleted(a.Problems, solved) {
				reply.Fail(ctx, comm.CodeAdvancedLocked)
				return
			}
		}
		if sub, err := a.Store.FindSubmission(u.ID, p.ID); err != nil {
			reply.Fail(ctx, comm.CodeDatabaseError)
			return
		} else if sub != nil {
			reply.Fail(ctx, comm.CodeSubmitDuplicate)
			return
		}
		if !a.Cooldown.Allow(u.ID) {
			reply.Fail(ctx, comm.CodeCooldown)
			return
		}
		res, err := a.Judge.Run(ctx.Request.Context(), c.DockerName, p)
		if err != nil {
			if errors.Is(err, judge.ErrTimeout) {
				reply.Fail(ctx, comm.CodeJudgeTimeout)
				return
			}
			if errors.Is(err, judge.ErrUnavailable) {
				reply.Fail(ctx, comm.CodeJudgeBusy)
				return
			}
			nlog.Pick().WithContext(ctx).WithError(err).Error("judge failed")
			reply.Fail(ctx, comm.CodeUnknownError)
			return
		}
		if res.ExitCode != 0 {
			reply.Success(ctx, verifyResp{Correct: false, Message: "条件尚未满足", Output: res.Output})
			return
		}
		sub := &model.Submission{UserID: u.ID, QuestionID: p.ID, ContainerID: c.ContainerID}
		if err := a.Store.CreateSubmission(sub); err != nil {
			if errors.Is(err, gorm.ErrDuplicatedKey) {
				reply.Fail(ctx, comm.CodeSubmitDuplicate)
				return
			}
			nlog.Pick().WithContext(ctx).WithError(err).Error("create submission failed")
			reply.Fail(ctx, comm.CodeDatabaseError)
			return
		}
		reply.Success(ctx, verifyResp{Correct: true, Score: p.Score, Message: "答案正确"})
	}
}

type infoResp struct {
	UserID            int64           `json:"user_id"`
	Username          string          `json:"username"`
	TotalScore        int             `json:"total_score"`
	BasicScore        int             `json:"basic_score"`
	AdvancedScore     int             `json:"advanced_score"`
	BasicCompleted    bool            `json:"basic_completed"`
	AdvancedUnlocked  bool            `json:"advanced_unlocked"`
	Containers        []containerView `json:"containers"`
	CompletedProblems []problemView   `json:"completed_problems"`
	AllProblems       []problemView   `json:"all_problems"`
}

type containerView struct {
	ContainerID string `json:"container_id"`
	DockerName  string `json:"docker_name"`
	Tier        string `json:"tier"`
	Status      string `json:"status"`
}

type problemView struct {
	ID          int64  `json:"id"`
	Name        string `json:"name"`
	Tier        string `json:"tier"`
	Score       int    `json:"score"`
	Order       int    `json:"order"`
	Description string `json:"description"`
	Solved      bool   `json:"solved"`
}

func InfoHandler() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		var req struct {
			Token string `json:"token"`
		}
		if !shared.Bind(ctx, &req) {
			return
		}
		a := app.Pick()
		c, ok := shared.ContainerByToken(ctx, req.Token)
		if !ok {
			return
		}
		u, err := a.Store.FindUserByID(c.UserID)
		if err != nil || u == nil {
			reply.Fail(ctx, comm.CodeContainerNotRegistered)
			return
		}
		solved, err := progress.SolvedMap(a.Store, u.ID)
		if err != nil {
			reply.Fail(ctx, comm.CodeDatabaseError)
			return
		}
		cs, err := a.Store.ListContainersByUser(u.ID)
		if err != nil {
			reply.Fail(ctx, comm.CodeDatabaseError)
			return
		}
		cv := make([]containerView, 0, len(cs))
		for _, x := range cs {
			cv = append(cv, containerView{ContainerID: x.ContainerID, DockerName: x.DockerName, Tier: x.Tier, Status: x.Status})
		}
		all := make([]problemView, 0)
		completed := make([]problemView, 0)
		for _, p := range a.Problems.All() {
			pv := problemView{ID: p.ID, Name: p.Name, Tier: p.Tier, Score: p.Score, Order: p.Order, Description: p.Description, Solved: solved[p.ID]}
			all = append(all, pv)
			if pv.Solved {
				completed = append(completed, pv)
			}
		}
		reply.Success(ctx, infoResp{
			UserID:            u.ID,
			Username:          u.Username,
			TotalScore:        progress.Score(a.Problems, solved),
			BasicScore:        progress.ScoreByTier(a.Problems, solved, model.TierBasic),
			AdvancedScore:     progress.ScoreByTier(a.Problems, solved, model.TierAdvanced),
			BasicCompleted:    progress.BasicCompleted(a.Problems, solved),
			AdvancedUnlocked:  progress.BasicCompleted(a.Problems, solved),
			Containers:        cv,
			CompletedProblems: completed,
			AllProblems:       all,
		})
	}
}

func ShowHandler() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		tok := ctx.Query("token")
		if _, ok := shared.ContainerByToken(ctx, tok); !ok {
			return
		}
		id, err := strconv.ParseInt(ctx.Param("id"), 10, 64)
		if err != nil {
			reply.Fail(ctx, comm.CodeParameterInvalid)
			return
		}
		p, ok := app.Pick().Problems.Get(id)
		if !ok {
			reply.Fail(ctx, comm.CodeProblemNotFound)
			return
		}
		reply.Success(ctx, problemView{ID: p.ID, Name: p.Name, Tier: p.Tier, Score: p.Score, Order: p.Order, Description: p.Description})
	}
}
