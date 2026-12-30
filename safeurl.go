package uri

import "strings"

// attributeEscaper percent-encodes every character in attributeBreakers
var attributeEscaper = strings.NewReplacer(
	`"`, "%22",
	"'", "%27",
	"<", "%3C",
	">", "%3E",
	"`", "%60",
	" ", "%20",
)

// SafeURL accepts exactly what IsSafeRedirectURL accepts, and returns an escaped copy of
// raw that is safe to place in an HTML attribute of any quote style, or "" if raw is unsafe.
func SafeURL(raw string) string {

	// Returning "" lets the consumer omit the attribute rather than emit a dangerous one.

	// RULE: Accept exactly what IsSafeRedirectURL accepts, by asking the same helper
	// it asks. The rejection rules live in parseSafeURL and nowhere else.
	parsed, safe := parseSafeURL(raw)

	if !safe {
		return ""
	}

	// url.URL.String encodes the path and fragment but copies the query and an opaque value
	// as they are, so encode what is left. The host cannot hold any: parseSafeURL refuses it.
	return attributeEscaper.Replace(parsed.String())
}
