package failguard

import (
	"testing"
	"time"
)

func TestLockUnlockAndLongLock(t *testing.T) {
	now := time.Unix(0, 0)
	m := New(2, time.Minute, 10*time.Minute)
	m.Now = func() time.Time { return now }
	m.Fail("alice|127.0.0.1")
	if ok, _ := m.Check("alice|127.0.0.1"); !ok {
		t.Fatal("首次失败后不应锁定")
	}
	m.Fail("alice|127.0.0.1")
	if ok, left := m.Check("alice|127.0.0.1"); ok || left != time.Minute {
		t.Fatalf("达到阈值后应锁定一分钟，ok=%v left=%v", ok, left)
	}
	m.Fail("alice|127.0.0.1")
	m.Fail("alice|127.0.0.1")
	if ok, left := m.Check("alice|127.0.0.1"); ok || left != 10*time.Minute {
		t.Fatal("持续失败应升级为长锁定")
	}
	m.UnlockPrefix("alice|")
	if ok, _ := m.Check("alice|127.0.0.1"); !ok {
		t.Fatal("管理员解锁后应允许登录")
	}
	m.Fail("alice|127.0.0.1")
	m.Success("alice|127.0.0.1")
	if len(m.state) != 0 {
		t.Fatal("登录成功后应清空失败状态")
	}
}
