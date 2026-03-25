package utils_test

import (
	"testing"

	"paytabs/transaction-engine/internal/utils"
)

func TestHashPIN(t *testing.T) {
	const expected = "03ac674216f3e15c761ee1a5e255f067953623c8b388b4459e13f978d7c846f4"

	got := utils.HashPIN("1234")
	if got != expected {
		t.Errorf("HashPIN(\"1234\") = %q, want %q", got, expected)
	}
}

func TestHashPINDifferentPins(t *testing.T) {
	if utils.HashPIN("1234") == utils.HashPIN("5678") {
		t.Error("different PINs must produce different hashes")
	}
}

func TestHashPINIsDeterministic(t *testing.T) {
	if utils.HashPIN("9999") != utils.HashPIN("9999") {
		t.Error("hashing the same PIN twice must return the same digest")
	}
}
