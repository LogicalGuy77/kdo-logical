package opencode

import (
	"testing"
)

func TestComputeChecksum(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		data []byte
		want string
	}{
		{
			name: "empty data",
			data: []byte{},
			want: "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855",
		},
		{
			name: "hello world",
			data: []byte("hello world"),
			want: "b94d27b9934d3e08a52e52d7da7dabfac484efe37a5380ee9088f7ace2efcde9",
		},
		{
			name: "single byte",
			data: []byte{0x00},
			want: "6e340b9cffb37a989ca544e6bb780a2c78901d3fb33738768511a30617afa01d",
		},
		{
			name: "binary data",
			data: []byte{0xDE, 0xAD, 0xBE, 0xEF},
			want: "5f78c33274e43fa9de5659265c1d917e25c03722dcb0b8d27db8d5feaa813953",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got := ComputeChecksum(tt.data)
			if got != tt.want {
				t.Errorf("ComputeChecksum() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestComputeChecksumReturnsLowercase(t *testing.T) {
	t.Parallel()

	data := []byte("test data")
	checksum := ComputeChecksum(data)

	for _, c := range checksum {
		if c >= 'A' && c <= 'Z' {
			t.Errorf("ComputeChecksum() returned uppercase character: %c", c)
		}
	}
}

func TestComputeChecksumLength(t *testing.T) {
	t.Parallel()

	// SHA256 produces 32 bytes = 64 hex characters
	data := []byte("any data")
	checksum := ComputeChecksum(data)

	if len(checksum) != 64 {
		t.Errorf("ComputeChecksum() length = %d, want 64", len(checksum))
	}
}

func TestVerifyChecksum(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		data     []byte
		expected string
		want     bool
	}{
		{
			name:     "valid checksum lowercase",
			data:     []byte("hello world"),
			expected: "b94d27b9934d3e08a52e52d7da7dabfac484efe37a5380ee9088f7ace2efcde9",
			want:     true,
		},
		{
			name:     "valid checksum uppercase",
			data:     []byte("hello world"),
			expected: "B94D27B9934D3E08A52E52D7DA7DABFAC484EFE37A5380EE9088F7ACE2EFCDE9",
			want:     true,
		},
		{
			name:     "valid checksum mixed case",
			data:     []byte("hello world"),
			expected: "B94d27b9934D3e08a52E52d7da7DabfaC484efe37A5380ee9088F7ace2EfcdE9",
			want:     true,
		},
		{
			name:     "invalid checksum",
			data:     []byte("hello world"),
			expected: "0000000000000000000000000000000000000000000000000000000000000000",
			want:     false,
		},
		{
			name:     "empty data valid checksum",
			data:     []byte{},
			expected: "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855",
			want:     true,
		},
		{
			name:     "wrong length checksum",
			data:     []byte("test"),
			expected: "abc123",
			want:     false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got := VerifyChecksum(tt.data, tt.expected)
			if got != tt.want {
				t.Errorf("VerifyChecksum() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestVerifyChecksumRoundTrip(t *testing.T) {
	t.Parallel()

	testData := [][]byte{
		{},
		[]byte("hello"),
		[]byte("hello world"),
		{0x00, 0x01, 0x02, 0x03},
		[]byte("a longer string with more content to hash"),
	}

	for _, data := range testData {
		checksum := ComputeChecksum(data)
		if !VerifyChecksum(data, checksum) {
			t.Errorf("Round-trip failed for data %v", data)
		}
	}
}

func TestVerifyChecksumDifferentData(t *testing.T) {
	t.Parallel()

	data1 := []byte("hello")
	data2 := []byte("world")

	checksum1 := ComputeChecksum(data1)

	if VerifyChecksum(data2, checksum1) {
		t.Error("VerifyChecksum should return false for different data")
	}
}
