package uri

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// TestValidateHostname_TooLong verifies that ValidateHostname rejects a domain longer than 253 characters
func TestValidateHostname_TooLong(t *testing.T) {

	// A domain longer than 253 characters is invalid (RFC 1035).
	// Build it from valid 50-char segments so length is the only failure.
	segment := strings.Repeat("a", 50)
	hostname := strings.Join([]string{segment, segment, segment, segment, segment, "com"}, ".")
	require.Greater(t, len(hostname), 253)

	err := ValidateHostname(hostname)
	require.Error(t, err)
}

// TestValidateHostname_LongestAllowed verifies that ValidateHostname accepts a domain of exactly
// 253 characters and rejects one of 254
func TestValidateHostname_LongestAllowed(t *testing.T) {

	// Three labels of 63 characters, plus "." and ".com", leave 57 for the label between them
	segment := strings.Repeat("a", 63)
	prefix := segment + "." + segment + "." + segment + "."

	longest := prefix + strings.Repeat("a", 57) + ".com"
	require.Len(t, longest, 253)
	require.NoError(t, ValidateHostname(longest))

	tooLong := prefix + strings.Repeat("a", 58) + ".com"
	require.Len(t, tooLong, 254)
	require.Error(t, ValidateHostname(tooLong))
}

// TestValidateHostname_SegmentTooLong verifies that ValidateHostname rejects a label longer than 63 characters
func TestValidateHostname_SegmentTooLong(t *testing.T) {

	// A single label longer than 63 characters is invalid (RFC 1035)
	hostname := strings.Repeat("a", 64) + ".com"
	err := ValidateHostname(hostname)
	require.Error(t, err)
}

// TestValidateHostname_Valid verifies that ValidateHostname accepts a public domain, a local name, and an IP address
func TestValidateHostname_Valid(t *testing.T) {
	require.NoError(t, ValidateHostname("example.com"))
	require.NoError(t, ValidateHostname("localhost"))
	require.NoError(t, ValidateHostname("127.0.0.1"))
}
