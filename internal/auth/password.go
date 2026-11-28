package auth

import (
	"errors"
	"net/mail"
	"strings"
	"unicode/utf8"

	"golang.org/x/crypto/bcrypt"
)

var (
	ErrEmail    = errors.New("Enter a valid email address")
	ErrPassword = errors.New("Password must contain at least 8 characters and at most 72 UTF-8 bytes")
)

func NormalizeEmail(raw string) (string, error) {
	email := strings.ToLower(strings.TrimSpace(raw))
	if len(email) > 254 {
		return "", ErrEmail
	}
	parsed, err := mail.ParseAddress(email)
	if err != nil || parsed.Address != email {
		return "", ErrEmail
	}
	return email, nil
}

func HashPassword(password string) (string, error) {
	if len(password) > 72 || utf8.RuneCountInString(password) < 8 {
		return "", ErrPassword
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	return string(hash), err
}

func PasswordMatches(hash, password string) bool {
	// Use the same work factor when no account has this email.
	missing := hash == ""
	if missing {
		hash = "$2y$10$B6/UqhI2cWrrY5FMs4YvFeGeFd3DrED/3WAGSGy.Yxkc0sBA2GYVi"
	}
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	return err == nil && !missing
}
