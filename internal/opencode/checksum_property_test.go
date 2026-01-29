//go:build property

package opencode

import (
	"bytes"
	"regexp"
	"strings"
	"testing"

	"github.com/leanovate/gopter"
	"github.com/leanovate/gopter/gen"
	"github.com/leanovate/gopter/prop"
)

// hexPattern matches valid lowercase hex strings.
var hexPattern = regexp.MustCompile(`^[0-9a-f]+$`)

// genByteSlice generates byte slices of varying sizes for testing.
// Constrains to reasonable sizes to keep tests fast.
func genByteSlice() gopter.Gen {
	return gen.SliceOf(gen.UInt8())
}

// genTwoByteSlices generates two independent byte slices for comparison testing.
// Uses CombineGens to generate two slices; distinctness is checked in the property.
func genTwoByteSlices() gopter.Gen {
	return gopter.CombineGens(
		gen.SliceOf(gen.UInt8()),
		gen.SliceOf(gen.UInt8()),
	).Map(func(values []interface{}) [2][]byte {
		data1 := values[0].([]uint8)
		data2 := values[1].([]uint8)
		return [2][]byte{data1, data2}
	})
}

// TestProperty_ChecksumVerificationRoundTrip tests Property 5 from the design document:
// For any byte array, computing its SHA256 checksum and then verifying against that
// same checksum must return true, and verifying against any different checksum must
// return false.
//
// **Validates: Requirements 1.2**
func TestProperty_ChecksumVerificationRoundTrip(t *testing.T) {
	properties := gopter.NewProperties(gopter.DefaultTestParameters())

	// Property 1: Round-trip verification always succeeds
	// ComputeChecksum(data) verified by VerifyChecksum(data, checksum) returns true
	// **Validates: Requirements 1.2**
	properties.Property("round-trip: VerifyChecksum(data, ComputeChecksum(data)) == true", prop.ForAll(
		func(data []byte) bool {
			checksum := ComputeChecksum(data)
			verified := VerifyChecksum(data, checksum)
			if !verified {
				t.Logf("Round-trip failed for data of length %d: checksum=%s", len(data), checksum)
				return false
			}
			return true
		},
		genByteSlice(),
	))

	// Property 2: Different data produces different checksums (with high probability)
	// VerifyChecksum(data1, ComputeChecksum(data2)) returns false when data1 != data2
	// **Validates: Requirements 1.2**
	properties.Property("different data: VerifyChecksum(data1, ComputeChecksum(data2)) == false when data1 != data2", prop.ForAll(
		func(pair [2][]byte) bool {
			data1 := pair[0]
			data2 := pair[1]

			// Skip if data is equal - we only test distinct data
			if bytes.Equal(data1, data2) {
				return true
			}

			checksum2 := ComputeChecksum(data2)
			verified := VerifyChecksum(data1, checksum2)
			if verified {
				t.Logf("Different data verification should fail: data1 len=%d, data2 len=%d, checksum=%s",
					len(data1), len(data2), checksum2)
				return false
			}
			return true
		},
		genTwoByteSlices(),
	))

	// Property 3: Checksum length is always 64 characters (SHA256 = 256 bits = 64 hex chars)
	// **Validates: Requirements 1.2**
	properties.Property("checksum length is always 64 characters", prop.ForAll(
		func(data []byte) bool {
			checksum := ComputeChecksum(data)
			if len(checksum) != 64 {
				t.Logf("Checksum length mismatch: expected 64, got %d for data of length %d",
					len(checksum), len(data))
				return false
			}
			return true
		},
		genByteSlice(),
	))

	// Property 4: Checksum format is always lowercase hex
	// **Validates: Requirements 1.2**
	properties.Property("checksum format is lowercase hex", prop.ForAll(
		func(data []byte) bool {
			checksum := ComputeChecksum(data)
			if !hexPattern.MatchString(checksum) {
				t.Logf("Checksum is not lowercase hex: %s", checksum)
				return false
			}
			// Double-check no uppercase letters
			if strings.ToLower(checksum) != checksum {
				t.Logf("Checksum contains uppercase: %s", checksum)
				return false
			}
			return true
		},
		genByteSlice(),
	))

	// Property 5: Case insensitivity - VerifyChecksum works with uppercase
	// **Validates: Requirements 1.2**
	properties.Property("case insensitivity: uppercase checksum verifies", prop.ForAll(
		func(data []byte) bool {
			checksum := ComputeChecksum(data)
			uppercaseChecksum := strings.ToUpper(checksum)
			verified := VerifyChecksum(data, uppercaseChecksum)
			if !verified {
				t.Logf("Uppercase checksum verification failed: %s", uppercaseChecksum)
				return false
			}
			return true
		},
		genByteSlice(),
	))

	// Property 6: Case insensitivity - VerifyChecksum works with mixed case
	// **Validates: Requirements 1.2**
	properties.Property("case insensitivity: mixed case checksum verifies", prop.ForAll(
		func(data []byte) bool {
			checksum := ComputeChecksum(data)
			// Create mixed case by alternating upper/lower
			mixedCase := make([]byte, len(checksum))
			for i, c := range []byte(checksum) {
				if i%2 == 0 {
					mixedCase[i] = byte(strings.ToUpper(string(c))[0])
				} else {
					mixedCase[i] = c
				}
			}
			verified := VerifyChecksum(data, string(mixedCase))
			if !verified {
				t.Logf("Mixed case checksum verification failed: %s", string(mixedCase))
				return false
			}
			return true
		},
		genByteSlice(),
	))

	properties.TestingRun(t)
}

// TestProperty_ChecksumDeterminism tests that checksum computation is deterministic.
//
// **Validates: Requirements 1.2**
func TestProperty_ChecksumDeterminism(t *testing.T) {
	properties := gopter.NewProperties(gopter.DefaultTestParameters())

	// Property: Same data always produces same checksum
	// **Validates: Requirements 1.2**
	properties.Property("determinism: same data produces same checksum", prop.ForAll(
		func(data []byte) bool {
			checksum1 := ComputeChecksum(data)
			checksum2 := ComputeChecksum(data)
			if checksum1 != checksum2 {
				t.Logf("Non-deterministic checksum: %s != %s", checksum1, checksum2)
				return false
			}
			return true
		},
		genByteSlice(),
	))

	properties.TestingRun(t)
}

// TestProperty_ChecksumEmptyData tests checksum behavior with empty data.
//
// **Validates: Requirements 1.2**
func TestProperty_ChecksumEmptyData(t *testing.T) {
	properties := gopter.NewProperties(gopter.DefaultTestParameters())

	// Property: Empty data produces valid checksum
	// **Validates: Requirements 1.2**
	properties.Property("empty data produces valid 64-char lowercase hex checksum", prop.ForAll(
		func(_ int) bool {
			emptyData := []byte{}
			checksum := ComputeChecksum(emptyData)

			if len(checksum) != 64 {
				t.Logf("Empty data checksum length: %d", len(checksum))
				return false
			}

			if !hexPattern.MatchString(checksum) {
				t.Logf("Empty data checksum not hex: %s", checksum)
				return false
			}

			// Verify round-trip
			if !VerifyChecksum(emptyData, checksum) {
				t.Logf("Empty data round-trip failed")
				return false
			}

			return true
		},
		gen.IntRange(0, 10),
	))

	properties.TestingRun(t)
}

// TestProperty_ChecksumInvalidExpected tests that invalid expected checksums fail verification.
//
// **Validates: Requirements 1.2**
func TestProperty_ChecksumInvalidExpected(t *testing.T) {
	properties := gopter.NewProperties(gopter.DefaultTestParameters())

	// Property: Wrong length checksum fails verification
	// **Validates: Requirements 1.2**
	properties.Property("wrong length checksum fails verification", prop.ForAll(
		func(data []byte, wrongLength int) bool {
			// Skip valid length
			if wrongLength == 64 {
				return true
			}

			wrongChecksum := strings.Repeat("a", wrongLength)
			verified := VerifyChecksum(data, wrongChecksum)
			if verified {
				t.Logf("Wrong length checksum should fail: length=%d", wrongLength)
				return false
			}
			return true
		},
		genByteSlice(),
		gen.IntRange(0, 128).SuchThat(func(n interface{}) bool {
			return n.(int) != 64
		}),
	))

	// Property: Modified checksum fails verification
	// **Validates: Requirements 1.2**
	properties.Property("modified checksum fails verification", prop.ForAll(
		func(data []byte, modifyIdx int) bool {
			checksum := ComputeChecksum(data)
			if len(checksum) == 0 {
				return true
			}

			// Modify one character
			idx := modifyIdx % len(checksum)
			modified := []byte(checksum)
			// Change the character to something different
			if modified[idx] == 'a' {
				modified[idx] = 'b'
			} else {
				modified[idx] = 'a'
			}

			verified := VerifyChecksum(data, string(modified))
			if verified {
				t.Logf("Modified checksum should fail: original=%s, modified=%s",
					checksum, string(modified))
				return false
			}
			return true
		},
		genByteSlice(),
		gen.IntRange(0, 63),
	))

	properties.TestingRun(t)
}

// TestProperty_ChecksumCollisionResistance tests that different data produces different checksums.
// Note: This is a probabilistic test - SHA256 collisions are astronomically unlikely.
//
// **Validates: Requirements 1.2**
func TestProperty_ChecksumCollisionResistance(t *testing.T) {
	properties := gopter.NewProperties(gopter.DefaultTestParameters())

	// Property: Different data produces different checksums
	// **Validates: Requirements 1.2**
	properties.Property("different data produces different checksums", prop.ForAll(
		func(pair [2][]byte) bool {
			data1 := pair[0]
			data2 := pair[1]

			// Skip if data is equal
			if bytes.Equal(data1, data2) {
				return true
			}

			checksum1 := ComputeChecksum(data1)
			checksum2 := ComputeChecksum(data2)

			if checksum1 == checksum2 {
				t.Logf("Collision detected (extremely unlikely): data1 len=%d, data2 len=%d, checksum=%s",
					len(data1), len(data2), checksum1)
				return false
			}
			return true
		},
		genTwoByteSlices(),
	))

	properties.TestingRun(t)
}
