package cooldown

import (
	"sync"
	"time"
)

// Manager 单实例内存提交冷却。50 人单机场景不引入 Redis。
type Manager struct {
	mu   sync.Mutex
	last map[int64]time.Time
	d    time.Duration

	// Now 便于测试注入
	Now func() time.Time
}

func New(d time.Duration) *Manager {
	if d <= 0 {
		d = 3 * time.Second
	}
	return &Manager{last: make(map[int64]time.Time), d: d, Now: time.Now}
}

// Allow 判断用户是否可以提交；允许时立即占用冷却窗口。
func (m *Manager) Allow(userID int64) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	now := m.Now()
	if last, ok := m.last[userID]; ok && now.Sub(last) < m.d {
		return false
	}
	m.last[userID] = now
	return true
}

// Cleanup 删除长时间未提交的条目，避免 map 无限增长。
func (m *Manager) Cleanup() {
	m.mu.Lock()
	defer m.mu.Unlock()
	cutoff := m.Now().Add(-10 * m.d)
	for id, t := range m.last {
		if t.Before(cutoff) {
			delete(m.last, id)
		}
	}
}
