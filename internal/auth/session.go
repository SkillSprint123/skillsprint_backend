package auth

import (
	"crypto/rand"
	"encoding/hex"
	"strings"
	"time"
)

const SessionLifetime = 7 * 24 * time.Hour

func NewSessionToken() string {
	var secret [32]byte
	rand.Read(secret[:])
	return hex.EncodeToString(secret[:])
}

func SessionToken(authorization string) string {
	parts := strings.Fields(authorization)
	if len(parts) != 2 || !strings.EqualFold(parts[0], "Session") || len(parts[1]) != 64 {
		return ""
	}
	return parts[1]
}
