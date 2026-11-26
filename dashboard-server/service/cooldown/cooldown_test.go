package cooldown

import (
	"sync"
	"testing"
	"time"
)

func TestAllowAndCleanup(t *testing.T) {
	now := time.Unix(100, 0)
	m := New(3 * time.Second)
	m.Now = func() time.Time { return now }
	if !m.Allow(1) || m.Allow(1) {
		t.Fatal("3 秒冷却窗口内只允许一次提交")
	}
	if !m.Allow(2) {
		t.Fatal("不同用户不应共享冷却")
	}
	now = now.Add(3 * time.Second)
	if !m.Allow(1) {
		t.Fatal("冷却结束后应允许提交")
	}
	now = now.Add(time.Hour)
	m.Cleanup()
	if len(m.last) != 0 {
		t.Fatal("清理后不应残留过期条目")
	}
}

func TestAllowConcurrent(t *testing.T) {
	m := New(time.Minute)
	var wg sync.WaitGroup
	var allowed int
	var mu sync.Mutex
	for i := 0; i < 64; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if m.Allow(42) {
				mu.Lock()
				allowed++
				mu.Unlock()
			}
		}()
	}
	wg.Wait()
	if allowed != 1 {
		t.Fatalf("并发提交只允许一次，实际 %d", allowed)
	}
}
