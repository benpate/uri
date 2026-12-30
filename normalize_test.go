package uri

import (
	"strings"
	"testing"
	"unicode"

	"github.com/stretchr/testify/require"
	"golang.org/x/net/idna"
)

// TestNormalizeHost verifies that NormalizeHost reduces a bare host, "host:port", URL,
// userinfo, or IPv6 literal to its lower-cased bare host
func TestNormalizeHost(t *testing.T) {

	do := func(input string, expected string) {
		require.Equal(t, expected, NormalizeHost(input), "input: %q", input)
	}

	// Bare hostnames pass through (lower-cased)
	do("localhost", "localhost")
	do("example.com", "example.com")
	do("EXAMPLE.com", "example.com")
	do("veronica.local", "veronica.local")

	// "host:port" has its port stripped, even without a scheme
	do("localhost:3000", "localhost")
	do("example.com:443", "example.com")
	do("EXAMPLE.com:80", "example.com")
	do("192.168.1.5:443", "192.168.1.5")

	// Full URLs of any scheme yield just the host
	do("https://localhost/path", "localhost")
	do("http://localhost:3000/x?y=1", "localhost")
	do("ftp://localhost/x", "localhost")
	do("HTTPS://LocalHost/PATH", "localhost")

	// No-scheme values with a path still resolve the host
	do("localhost/path", "localhost")

	// A value that begins with its path, query, or fragment names no host
	do("/path", "")
	do("?q=1", "")
	do("#fragment", "")

	// Userinfo is stripped, with or without a scheme
	do("https://user@localhost", "localhost")
	do("user:pass@localhost:8080", "localhost")
	do("@sarah@sky.net", "sky.net")
	do("@example.com", "example.com")

	// IPv6 literals are returned unbracketed (and MAY contain colons)
	do("https://[::1]:8080/x", "::1")
	do("[::1]:8080", "::1")
	do("::1", "::1")
	do("[2001:db8::1]", "2001:db8::1")

	// An unclosed bracket is not an IPv6 literal, so only the port is removed
	do("[localhost:80", "[localhost")

	// Trailing dots and empty input
	do("internal.local.", "internal.local.")
	do("https://internal.local./x", "internal.local.")
	do("", "")
}

// TestNormalizeHost_LookalikeStaysApart verifies that no letter outside ASCII is lower-cased onto the
// name of a domain that DNS would not resolve it to
func TestNormalizeHost_LookalikeStaysApart(t *testing.T) {

	for letter := rune(unicode.MaxASCII + 1); letter <= unicode.MaxRune; letter++ {

		host := "v" + string(letter) + "ctim.com"
		normalized := NormalizeHost(host)

		// A result that is still international cannot be mistaken for an ASCII name
		if strings.IndexFunc(normalized, func(r rune) bool { return r > unicode.MaxASCII }) >= 0 {
			continue
		}

		dialed, err := idna.Lookup.ToASCII(host)
		require.NoError(t, err, "letter %U", letter)
		require.Equal(t, dialed, normalized, "letter %U", letter)
	}
}

// FuzzNormalizeHost verifies that NormalizeHost never panics, and always returns
// a lower-cased result with no slash
func FuzzNormalizeHost(f *testing.F) {

	f.Add("https://example.com:8080/path?query=1")
	f.Add("user:pass@[::1]:443")
	f.Add("EXAMPLE.COM")
	f.Add("localhost")
	f.Add("")

	f.Fuzz(func(t *testing.T, input string) {

		// Colons are not checked: an IPv6 result is unbracketed, so it may hold them
		result := NormalizeHost(input)
		require.Equal(t, strings.ToLower(result), result, "result should be lower-cased")
		require.NotContains(t, result, "/", "result should not contain a slash")
	})
}
