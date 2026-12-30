package uri_test

import (
	"fmt"
	"net"
	"syscall"

	"github.com/benpate/derp"
	"github.com/benpate/uri"
)

// Example turns an address that a person typed into a URL that is ready to use
func Example() {

	for _, input := range []string{"Example.com/about", "localhost:8080", "mailto:me@example.com"} {

		// Add the protocol that the person left out
		address := uri.PrependProtocol(input)

		if address == "" {
			fmt.Println(input, "is not a web address")
			continue
		}

		// Name the server, and where it is
		fmt.Println(address, "is on", uri.Hostname(address), "local:", uri.IsLocalURL(address))
	}
	// Output:
	// https://Example.com/about is on example.com local: false
	// http://localhost:8080 is on localhost local: true
	// mailto:me@example.com is not a web address
}

// ExampleParseURL requires an http(s) scheme and a valid hostname, which url.Parse does not
func ExampleParseURL() {

	parsed, err := uri.ParseURL("https://example.com/about")
	fmt.Println(parsed.Hostname(), err)

	_, err = uri.ParseURL("ftp://example.com/about")
	fmt.Println(derp.Message(err))
	// Output:
	// example.com <nil>
	// URL scheme must be http or https
}

// ExampleValidateHostname reports what is wrong with a hostname
func ExampleValidateHostname() {
	fmt.Println(uri.ValidateHostname("example.com"))
	fmt.Println(derp.Message(uri.ValidateHostname("example.notarealtld")))
	fmt.Println(derp.Message(uri.ValidateHostname("exam_ple.com")))
	// Output:
	// <nil>
	// Invalid top-level domain
	// Domain segment contains invalid characters
}

// ExampleHostname finds the host in a value of any shape
func ExampleHostname() {
	fmt.Println(uri.Hostname("https://user:pass@Example.com:8080/path?x=1"))
	fmt.Println(uri.Hostname("example.com:8080"))
	fmt.Println(uri.Hostname("[::1]:8080"))
	// Output:
	// example.com
	// example.com
	// ::1
}

// ExampleIsLocalHostname chooses the servers that are on the local network
func ExampleIsLocalHostname() {
	fmt.Println(uri.IsLocalHostname("localhost:8080"))
	fmt.Println(uri.IsLocalHostname("192.168.1.10"))
	fmt.Println(uri.IsLocalHostname("printer.local"))
	fmt.Println(uri.IsLocalHostname("example.com"))
	// Output:
	// true
	// true
	// true
	// false
}

// ExampleIsPublicIP checks each address as it is dialed, so that a hostname which resolves to a
// private address is refused too
func ExampleIsPublicIP() {

	dialer := net.Dialer{
		Control: func(_ string, address string, _ syscall.RawConn) error {

			host, _, err := net.SplitHostPort(address)

			if err != nil {
				return derp.Wrap(err, "example.Control", "Unable to read address")
			}

			if uri.NotPublicIP(net.ParseIP(host)) {
				return derp.Forbidden("example.Control", "Refusing to connect to a private address")
			}

			return nil
		},
	}

	_, err := dialer.Dial("tcp", "127.0.0.1:80")
	fmt.Println("refused:", err != nil)

	fmt.Println(uri.IsPublicIP(net.ParseIP("8.8.8.8")))
	fmt.Println(uri.IsPublicIP(net.ParseIP("169.254.169.254")))
	// Output:
	// refused: true
	// true
	// false
}

// ExampleIsSameOrigin compares the scheme, host, and port of two URLs
func ExampleIsSameOrigin() {
	fmt.Println(uri.IsSameOrigin("https://example.com/a", "https://example.com:443/b"))
	fmt.Println(uri.IsSameOrigin("https://example.com/a", "http://example.com/a"))
	// Output:
	// true
	// false
}

// ExampleIsSameHost compares a URL with a Fediverse handle, by host alone
func ExampleIsSameHost() {
	fmt.Println(uri.IsSameHost("https://example.com/users/sarah", "@sarah@example.com"))
	fmt.Println(uri.IsSameHost("https://example.com/users/sarah", "@sarah@example.org"))
	// Output:
	// true
	// false
}

// ExampleIsSafeRedirectURL accepts a path on this server or an http(s) URL, and nothing that a
// browser would read as something else
func ExampleIsSafeRedirectURL() {
	fmt.Println(uri.IsSafeRedirectURL("/inbox"))
	fmt.Println(uri.IsSafeRedirectURL("https://example.com/inbox"))
	fmt.Println(uri.IsSafeRedirectURL("javascript:alert(1)"))
	fmt.Println(uri.IsSafeRedirectURL(`/\example.com`))
	// Output:
	// true
	// true
	// false
	// false
}

// ExampleIsValidRedirectURL checks a destination named by a remote server, which must not be a
// path on this one
func ExampleIsValidRedirectURL() {
	fmt.Println(uri.IsValidRedirectURL("https://example.com/inbox"))
	fmt.Println(uri.IsValidRedirectURL("/signout"))
	// Output:
	// true
	// false
}

// ExampleSafeURL prepares a link from an unknown source for an HTML attribute
func ExampleSafeURL() {
	fmt.Printf("%q\n", uri.SafeURL(`https://example.com/?q="onclick='x'`))
	fmt.Printf("%q\n", uri.SafeURL("javascript:alert(1)"))
	// Output:
	// "https://example.com/?q=%22onclick=%27x%27"
	// ""
}

// ExamplePathAndQuery reduces any URL to a location on this server
func ExamplePathAndQuery() {
	fmt.Println(uri.PathAndQuery("https://example.com/inbox?page=2"))
	fmt.Println(uri.PathAndQuery("//example.com/inbox"))
	fmt.Println(uri.PathAndQuery("///example.com"))
	// Output:
	// /inbox?page=2
	// /inbox
	// /example.com
}
