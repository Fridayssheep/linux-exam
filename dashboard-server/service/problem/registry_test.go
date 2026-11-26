package problem

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func writeProblem(t *testing.T, root, name, meta string) {
	t.Helper()
	dir := filepath.Join(root, name)
	if err := os.MkdirAll(dir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "meta.yaml"), []byte(meta), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "verify.sh"), []byte("#!/bin/bash\nexit 0\n"), 0755); err != nil {
		t.Fatal(err)
	}
}

func TestLoadAndBasicComplete(t *testing.T) {
	root := t.TempDir()
	writeProblem(t, root, "basic/1_hello", "id: 1\nname: hello\ntier: basic\nscore: 50\nverify_script: verify.sh\n")
	writeProblem(t, root, "advanced/101_nginx", "id: 101\nname: nginx\ntier: advanced\nscore: 100\nverify_script: verify.sh\ntimeout: 5\ncooldown: 2\n")
	r, err := Load(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(r.All()) != 2 || r.BasicCount() != 1 {
		t.Fatalf("题目数量错误: %d/%d", len(r.All()), r.BasicCount())
	}
	if r.IsBasicComplete(map[int64]bool{}) || !r.IsBasicComplete(map[int64]bool{1: true}) {
		t.Fatal("basic 通关判断错误")
	}
	p, _ := r.Get(101)
	if p.Timeout != 5*time.Second || p.Cooldown != 2*time.Second {
		t.Fatal("题目超时/冷却未正确解析")
	}
}

func TestRejectInvalidProblems(t *testing.T) {
	root := t.TempDir()
	writeProblem(t, root, "bad", "id: 1\nname: bad\ntier: root\nscore: 1\nverify_script: verify.sh\n")
	if _, err := Load(root); err == nil {
		t.Fatal("非法 tier 应拒绝启动")
	}
	root = t.TempDir()
	writeProblem(t, root, "bad", "id: 1\nname: bad\ntier: basic\nscore: 1\nverify_script: ../../outside.sh\n")
	if _, err := Load(root); err == nil {
		t.Fatal("越界 verify_script 应拒绝启动")
	}
}
