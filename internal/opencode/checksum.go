package opencode

import (
	"crypto/sha256"
	"encoding/hex"
	"strings"
)

// ComputeChecksum computes the SHA256 checksum of data.
// Returns the checksum as a lowercase hex-encoded string.
func ComputeChecksum(data []byte) string {
	hash := sha256.Sum256(data)
	return hex.EncodeToString(hash[:])
}

// VerifyChecksum verifies that data matches the expected checksum.
// Comparison is case-insensitive to handle both uppercase and lowercase hex.
func VerifyChecksum(data []byte, expected string) bool {
	computed := ComputeChecksum(data)
	return strings.EqualFold(computed, expected)
}
