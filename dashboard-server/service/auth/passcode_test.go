package auth

import "testing"

func TestPasscode(t *testing.T) {
	if ValidatePasscode("12345") == nil || ValidatePasscode("123456") != nil {
		t.Fatal("口令长度校验不符合预期")
	}
	hash, err := HashPasscode("考试口令123")
	if err != nil {
		t.Fatal(err)
	}
	if !CheckPasscode(hash, "考试口令123") || CheckPasscode(hash, "wrong") {
		t.Fatal("口令哈希校验不符合预期")
	}
}
