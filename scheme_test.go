package uri

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// TestScheme verifies that Scheme returns a URL's scheme without the "://" suffix, and "" when
// the URL has no scheme or cannot be parsed
func TestScheme(t *testing.T) {

	do := func(input string, expected string) {
		require.Equal(t, expected, Scheme(input))
	}

	do("https://example.com", "https")
	do("http://example.com", "http")
	do("ftp://example.com", "ftp")
	do("mailto:ben@example.com", "mailto")

	// A bare hostname has no scheme
	do("example.com", "")

	// An unparseable URL returns an empty scheme
	do("https://x/%zz", "")
}

// TestIsValidScheme verifies that only the lowercase "http" and "https" schemes are valid
func TestIsValidScheme(t *testing.T) {

	require.True(t, IsValidScheme("http"))
	require.True(t, IsValidScheme("https"))

	require.False(t, IsValidScheme(""))
	require.False(t, IsValidScheme("ftp"))
	require.False(t, IsValidScheme("HTTP"))     // case sensitive
	require.False(t, IsValidScheme("https://")) // scheme does not include the suffix
}

// TestNotValidScheme verifies that NotValidScheme is the inverse of IsValidScheme
func TestNotValidScheme(t *testing.T) {

	require.False(t, NotValidScheme("http"))
	require.False(t, NotValidScheme("https"))

	require.True(t, NotValidScheme(""))
	require.True(t, NotValidScheme("ftp"))
}

// TestSchemeValid_Deprecated verifies that the deprecated names answer exactly as their replacements do
func TestSchemeValid_Deprecated(t *testing.T) {

	for _, scheme := range []string{"http", "https", "", "ftp", "HTTP", "https://"} {
		require.Equal(t, IsValidScheme(scheme), IsSchemeValid(scheme), "scheme=%q", scheme)
		require.Equal(t, NotValidScheme(scheme), NotSchemeValid(scheme), "scheme=%q", scheme)
	}
}

// TestGuessSchemeForHostname verifies that local hostnames get SchemeHTTP and all others get SchemeHTTPS
func TestGuessSchemeForHostname(t *testing.T) {

	// Local hostnames always use plain HTTP
	require.Equal(t, SchemeHTTP, GuessSchemeForHostname("localhost"))
	require.Equal(t, SchemeHTTP, GuessSchemeForHostname("127.0.0.1"))
	require.Equal(t, SchemeHTTP, GuessSchemeForHostname("10.0.0.4"))
	require.Equal(t, SchemeHTTP, GuessSchemeForHostname("192.168.1.1"))
	require.Equal(t, SchemeHTTP, GuessSchemeForHostname("server.local"))

	// Public hostnames always use HTTPS
	require.Equal(t, SchemeHTTPS, GuessSchemeForHostname("example.com"))
	require.Equal(t, SchemeHTTPS, GuessSchemeForHostname(""))
}
