package progress

import (
	"app/service/problem"
	"app/service/store"
)

func SolvedMap(st *store.Store, userID int64) (map[int64]bool, error) {
	subs, err := st.ListSubmissionsByUser(userID)
	if err != nil {
		return nil, err
	}
	m := make(map[int64]bool, len(subs))
	for _, s := range subs {
		m[s.QuestionID] = true
	}
	return m, nil
}

func BasicCompleted(reg *problem.Registry, solved map[int64]bool) bool {
	return reg.IsBasicComplete(solved)
}

func Score(reg *problem.Registry, solved map[int64]bool) int {
	total := 0
	for id := range solved {
		if p, ok := reg.Get(id); ok {
			total += p.Score
		}
	}
	return total
}

func ScoreByTier(reg *problem.Registry, solved map[int64]bool, tier string) int {
	total := 0
	for id := range solved {
		p, ok := reg.Get(id)
		if ok && p.Tier == tier {
			total += p.Score
		}
	}
	return total
}
