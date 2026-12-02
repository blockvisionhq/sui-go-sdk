package utils

import (
	"strings"
	"testing"

	"github.com/block-vision/sui-go-sdk/models"
)

func TestIsValidSuiAddress(t *testing.T) {
	valid := "0x" + strings.Repeat("ab", 32) // 32-byte hex address
	tests := []struct {
		input    string
		expected bool
		desc     string
	}{
		{valid, true, "full 32-byte hex address"},
		{"0xabc", true, "short hex address (left-padded by NormalizeSuiAddress)"},
		{"abc", true, "short hex address without 0x prefix"},
		{"0x" + strings.Repeat("ab", 33), false, "over-length (33 bytes) must be rejected, not panic"},
		{"0x" + strings.Repeat("z", 64), false, "non-hex characters must be rejected"},
		{"0xabg", false, "single non-hex digit must be rejected"},
		{"0x", false, "empty payload must be rejected"},
		{"", false, "empty string must be rejected"},
	}

	for _, test := range tests {
		t.Run(test.desc, func(t *testing.T) {
			// Must never panic, regardless of input length.
			got := IsValidSuiAddress(models.SuiAddress(test.input))
			if got != test.expected {
				t.Errorf("IsValidSuiAddress(%q) = %v, want %v", test.input, got, test.expected)
			}
		})
	}
}

func TestNormalizeSuiAddressOverLength(t *testing.T) {
	// An over-length input previously panicked with "negative Repeat count".
	in := "0x" + strings.Repeat("ab", 33) // 66 hex digits
	got := NormalizeSuiAddress(in)
	want := models.SuiAddress("0x" + strings.Repeat("ab", 33))
	if got != want {
		t.Errorf("NormalizeSuiAddress(%q) = %q, want %q", in, got, want)
	}
}

func TestNormalizeSuiAddress(t *testing.T) {
	tests := []struct {
		input       string
		expected    string
		description string
	}{
		{
			input:       "abc",
			expected:    "0x0000000000000000000000000000000000000000000000000000000000000abc",
			description: "lowercase without 0x",
		},
		{
			input:       "0xabc",
			expected:    "0x0000000000000000000000000000000000000000000000000000000000000abc",
			description: "with 0x, no forceAdd0x",
		},
		{
			input:       "0xABC",
			expected:    "0x0000000000000000000000000000000000000000000000000000000000000abc",
			description: "uppercase input, normalize to lowercase",
		},
		{
			input:       "abc",
			expected:    "0x0000000000000000000000000000000000000000000000000000000000000abc",
			description: "forceAdd0x with plain input",
		},
		{
			input:       "0xabc",
			expected:    "0x0000000000000000000000000000000000000000000000000000000000000abc",
			description: "forceAdd0x true keeps 0xabc and still pads correctly",
		},
	}

	for _, test := range tests {
		t.Run(test.input, func(t *testing.T) {
			result := NormalizeSuiAddress(test.input)
			if string(result) != test.expected {
				t.Errorf("expected %s, got %s", test.expected, result)
			}
		})
	}
}
