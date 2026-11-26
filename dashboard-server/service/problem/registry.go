package problem

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

const (
	TierBasic    = "basic"
	TierAdvanced = "advanced"
)

var (
	ErrInvalidTier = errors.New("题目层级非法")
	ErrDuplicateID = errors.New("题目 ID 重复")
)

// Problem 由宿主机上的 meta.yaml 描述。
type Problem struct {
	ID           int64   `yaml:"id" json:"id"`
	Name         string  `yaml:"name" json:"name"`
	Tier         string  `yaml:"tier" json:"tier"`
	Score        int     `yaml:"score" json:"score"`
	Order        int     `yaml:"order" json:"order"`
	Description  string  `yaml:"description" json:"description"`
	VerifyScript string  `yaml:"verify_script" json:"verify_script"`
	TimeoutSec   int     `yaml:"timeout" json:"timeout"`
	CooldownSec  int     `yaml:"cooldown" json:"cooldown"`
	Requires     []int64 `yaml:"requires" json:"requires"`

	Timeout    time.Duration `yaml:"-" json:"-"`
	Cooldown   time.Duration `yaml:"-" json:"-"`
	Dir        string        `yaml:"-" json:"-"`
	ScriptPath string        `yaml:"-" json:"-"`
}

// Registry 启动时加载的题目注册表。
type Registry struct {
	byID     map[int64]*Problem
	all      []*Problem
	basicIDs []int64
}

func Load(dir string) (*Registry, error) {
	r := &Registry{byID: make(map[int64]*Problem)}
	if dir == "" {
		return r, nil
	}
	if _, err := os.Stat(dir); err != nil {
		return nil, fmt.Errorf("题目目录不可用: %w", err)
	}
	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || d.Name() != "meta.yaml" {
			return nil
		}
		p, err := loadOne(path)
		if err != nil {
			return err
		}
		if _, exists := r.byID[p.ID]; exists {
			return fmt.Errorf("%w: %d", ErrDuplicateID, p.ID)
		}
		r.byID[p.ID] = p
		r.all = append(r.all, p)
		if p.Tier == TierBasic {
			r.basicIDs = append(r.basicIDs, p.ID)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	tierRank := func(t string) int {
		if t == TierBasic {
			return 0
		}
		return 1
	}
	sort.Slice(r.all, func(i, j int) bool {
		if r.all[i].Tier != r.all[j].Tier {
			return tierRank(r.all[i].Tier) < tierRank(r.all[j].Tier)
		}
		if r.all[i].Order != r.all[j].Order {
			return r.all[i].Order < r.all[j].Order
		}
		return r.all[i].ID < r.all[j].ID
	})
	sort.Slice(r.basicIDs, func(i, j int) bool { return r.basicIDs[i] < r.basicIDs[j] })
	return r, nil
}

func loadOne(metaPath string) (*Problem, error) {
	b, err := os.ReadFile(metaPath)
	if err != nil {
		return nil, err
	}
	var p Problem
	if err := yaml.Unmarshal(b, &p); err != nil {
		return nil, fmt.Errorf("解析 %s 失败: %w", metaPath, err)
	}
	if p.ID <= 0 {
		return nil, fmt.Errorf("%s: id 必须为正数", metaPath)
	}
	if p.Name == "" {
		return nil, fmt.Errorf("%s: name 不能为空", metaPath)
	}
	if p.Tier != TierBasic && p.Tier != TierAdvanced {
		return nil, fmt.Errorf("%s: %w: %s", metaPath, ErrInvalidTier, p.Tier)
	}
	if p.Score < 0 {
		return nil, fmt.Errorf("%s: score 不能为负", metaPath)
	}
	if p.VerifyScript == "" {
		return nil, fmt.Errorf("%s: verify_script 不能为空", metaPath)
	}
	dir := filepath.Dir(metaPath)
	script := filepath.Clean(filepath.Join(dir, p.VerifyScript))
	rel, err := filepath.Rel(dir, script)
	if err != nil || strings.HasPrefix(rel, "..") || filepath.IsAbs(rel) {
		return nil, fmt.Errorf("%s: verify_script 越界", metaPath)
	}
	if _, err := os.Stat(script); err != nil {
		return nil, fmt.Errorf("%s: verify_script 不存在: %w", metaPath, err)
	}
	p.Dir = dir
	p.ScriptPath = script
	if p.TimeoutSec <= 0 {
		p.TimeoutSec = 10
	}
	if p.CooldownSec <= 0 {
		p.CooldownSec = 3
	}
	p.Timeout = time.Duration(p.TimeoutSec) * time.Second
	p.Cooldown = time.Duration(p.CooldownSec) * time.Second
	return &p, nil
}

func (r *Registry) Get(id int64) (*Problem, bool) {
	p, ok := r.byID[id]
	return p, ok
}

func (r *Registry) All() []*Problem {
	out := make([]*Problem, len(r.all))
	copy(out, r.all)
	return out
}

func (r *Registry) BasicIDs() []int64 {
	out := make([]int64, len(r.basicIDs))
	copy(out, r.basicIDs)
	return out
}

func (r *Registry) BasicCount() int { return len(r.basicIDs) }

func (r *Registry) IsBasicComplete(solved map[int64]bool) bool {
	if len(r.basicIDs) == 0 {
		return false
	}
	for _, id := range r.basicIDs {
		if !solved[id] {
			return false
		}
	}
	return true
}
