package auth

import (
	"errors"
	"unicode/utf8"

	"golang.org/x/crypto/bcrypt"
)

var ErrInvalidPasscode = errors.New("口令长度需在 6~64 个字符之间")

func ValidatePasscode(p string) error {
	n := utf8.RuneCountInString(p)
	if n < 6 || n > 64 {
		return ErrInvalidPasscode
	}
	return nil
}

func HashPasscode(p string) (string, error) {
	if err := ValidatePasscode(p); err != nil {
		return "", err
	}
	b, err := bcrypt.GenerateFromPassword([]byte(p), bcrypt.DefaultCost)
	return string(b), err
}

func CheckPasscode(hash, p string) bool {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(p)) == nil
}
