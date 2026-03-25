package utils

import (
	"crypto/sha256"
	"encoding/hex"
)

func HashPIN(pin string) string {
	h := sha256.Sum256([]byte(pin))
	return hex.EncodeToString(h[:])
}
