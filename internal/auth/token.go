package auth

import (
	"crypto/sha256"
	"encoding/hex"
)

// TokenHash keeps raw API tokens out of persistent storage.
func TokenHash(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}
