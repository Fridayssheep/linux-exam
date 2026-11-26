package dashboard

import (
	"sort"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/zjutjh/mygo/foundation/reply"
	"github.com/zjutjh/mygo/nlog"

	"app/comm"
	"app/service/app"
	"app/service/progress"
)

type ScoreResp struct {
	Username         string    `json:"username"`
	BasicScore       int       `json:"basic_score"`
	AdvancedScore    int       `json:"advanced_score"`
	TotalScore       int       `json:"total_score"`
	BasicCompleted   bool      `json:"basic_completed"`
	AdvancedUnlocked bool      `json:"advanced_unlocked"`
	LastSubmit       time.Time `json:"last_submit"`
}

func ScoreHandler() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		a := app.Pick()
		users, err := a.Store.ListUsers()
		if err != nil {
			nlog.Pick().WithContext(ctx).Error("获取用户失败:", err)
			reply.Fail(ctx, comm.CodeDatabaseError)
			return
		}
		subs, err := a.Store.ListAllSubmissions()
		if err != nil {
			nlog.Pick().WithContext(ctx).Error("获取提交失败:", err)
			reply.Fail(ctx, comm.CodeDatabaseError)
			return
		}
		byUser := make(map[int64][]int64)
		last := make(map[int64]time.Time)
		for _, s := range subs {
			byUser[s.UserID] = append(byUser[s.UserID], s.QuestionID)
			if s.CreatedAt.After(last[s.UserID]) {
				last[s.UserID] = s.CreatedAt
			}
		}
		out := make([]ScoreResp, 0, len(users))
		for _, u := range users {
			solved := make(map[int64]bool)
			for _, id := range byUser[u.ID] {
				solved[id] = true
			}
			out = append(out, ScoreResp{
				Username:         u.Username,
				BasicScore:       progress.ScoreByTier(a.Problems, solved, "basic"),
				AdvancedScore:    progress.ScoreByTier(a.Problems, solved, "advanced"),
				TotalScore:       progress.Score(a.Problems, solved),
				BasicCompleted:   progress.BasicCompleted(a.Problems, solved),
				AdvancedUnlocked: progress.BasicCompleted(a.Problems, solved),
				LastSubmit:       last[u.ID],
			})
		}
		sort.Slice(out, func(i, j int) bool {
			if out[i].TotalScore != out[j].TotalScore {
				return out[i].TotalScore > out[j].TotalScore
			}
			if out[i].LastSubmit.IsZero() {
				return false
			}
			if out[j].LastSubmit.IsZero() {
				return true
			}
			return out[i].LastSubmit.Before(out[j].LastSubmit)
		})
		reply.Success(ctx, out)
	}
}
