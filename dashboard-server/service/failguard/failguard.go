package failguard

import (
	"sync"
	"time"
)

type entry struct {
	count       int
	lockedUntil time.Time
	last        time.Time
}

// Manager 单实例内存登录失败计数器。key 建议为 username|ip。
type Manager struct {
	mu       sync.Mutex
	state    map[string]*entry
	max      int
	lock     time.Duration
	longLock time.Duration

	Now func() time.Time
}

func New(max int, lock, longLock time.Duration) *Manager {
	if max <= 0 {
		max = 5
	}
	if lock <= 0 {
		lock = 5 * time.Minute
	}
	if longLock <= 0 {
		longLock = 15 * time.Minute
	}
	return &Manager{state: make(map[string]*entry), max: max, lock: lock, longLock: longLock, Now: time.Now}
}

// Check 返回是否允许尝试，以及剩余锁定时间。
func (m *Manager) Check(key string) (bool, time.Duration) {
	m.mu.Lock()
	defer m.mu.Unlock()
	now := m.Now()
	e := m.state[key]
	if e == nil {
		return true, 0
	}
	if e.lockedUntil.After(now) {
		return false, e.lockedUntil.Sub(now)
	}
	return true, 0
}

func (m *Manager) Fail(key string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	now := m.Now()
	e := m.state[key]
	if e == nil {
		e = &entry{}
		m.state[key] = e
	}
	e.count++
	e.last = now
	switch {
	case e.count >= m.max*2:
		e.lockedUntil = now.Add(m.longLock)
	case e.count >= m.max:
		e.lockedUntil = now.Add(m.lock)
	}
}

func (m *Manager) Success(key string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.state, key)
}

func (m *Manager) Unlock(key string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.state, key)
}

func (m *Manager) UnlockPrefix(prefix string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for k := range m.state {
		if len(k) >= len(prefix) && k[:len(prefix)] == prefix {
			delete(m.state, k)
		}
	}
}

func (m *Manager) Cleanup() {
	m.mu.Lock()
	defer m.mu.Unlock()
	now := m.Now()
	for k, e := range m.state {
		if e.lockedUntil.Before(now) && now.Sub(e.last) > 30*time.Minute {
			delete(m.state, k)
		}
	}
}
