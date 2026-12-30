package uri

import "net/url"

/******************************************
 * Schemes
 *
 * A Scheme is the addressing scheme used in a
 * URI, such as http or https, and DOES NOT
 * include the "://" suffix.
 ******************************************/

// Scheme returns the scheme portion of a URL (without the "://" suffix),
// or an empty string if the URL cannot be parsed.
func Scheme(uri string) string {
	parsedURL, err := url.Parse(uri)

	if err != nil {
		return ""
	}

	return parsedURL.Scheme
}

// IsValidScheme returns TRUE if the scheme is http or https
func IsValidScheme(scheme string) bool {
	return (scheme == SchemeHTTP) || (scheme == SchemeHTTPS)
}

// NotValidScheme returns TRUE if the scheme is NOT http or https
func NotValidScheme(scheme string) bool {
	return !IsValidScheme(scheme)
}

// IsSchemeValid returns TRUE if the scheme is http or https
//
// Deprecated: Use IsValidScheme instead.
func IsSchemeValid(scheme string) bool {
	return IsValidScheme(scheme)
}

// NotSchemeValid returns TRUE if the scheme is NOT http or https
//
// Deprecated: Use NotValidScheme instead.
func NotSchemeValid(scheme string) bool {
	return NotValidScheme(scheme)
}

// GuessSchemeForHostname returns SchemeHTTP for a host on the local network, and
// SchemeHTTPS for everything else.
func GuessSchemeForHostname(hostname string) string {

	if IsLocalHostname(hostname) {
		return SchemeHTTP
	}

	return SchemeHTTPS
}
