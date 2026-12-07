package derp

import (
	"maps"
	"net/http"
	"net/textproto"
	"net/url"
	"slices"
	"strings"
)

// RedactedValue replaces a value that carries a credential. It is exported so that
// a caller formatting its own output marks a redaction the same way derp does.
const RedactedValue = "[REDACTED]"

// redactedHeaders are the headers whose values are replaced when a transaction is
// recorded, keyed in canonical form.
//
// RULE: this map stays unexported, and callers reach it through IsSensitiveHeader.
// An exported map can be emptied by anyone who imports derp, which would silently
// disable redaction for the whole process.
var redactedHeaders = map[string]bool{
	"Authorization":       true,
	"Cookie":              true,
	"Proxy-Authorization": true,
	"Set-Cookie":          true,
	"Signature":           true,
	"X-Api-Key":           true,
}

// IsSensitiveHeader returns TRUE if a header carries a credential that must not be
// logged. Use it when formatting headers by hand; use RedactHeader when you have a map.
func IsSensitiveHeader(name string) bool {
	return redactedHeaders[textproto.CanonicalMIMEHeaderKey(name)]
}

// RedactHeader returns a copy of the provided headers with credential-bearing
// values replaced
func RedactHeader(header http.Header) http.Header {

	// RULE: copy before writing. These headers belong to a live http.Request or
	// http.Response, and redacting in place would strip the credential from the very
	// request that is still using it.
	result := header.Clone()

	if result == nil {
		return nil
	}

	// RULE: walk the map's OWN keys rather than looking up canonical names. A Header
	// built by hand can hold `authorization`, which no canonical lookup finds -- and
	// JSON serializes the raw map, so a missed key is a published credential.
	for name := range result {
		if redactedHeaders[textproto.CanonicalMIMEHeaderKey(name)] {
			result[name] = []string{RedactedValue}
		}
	}

	// A recorded error outlives the transaction it describes: it is wrapped, returned,
	// serialized, and written to a log somebody else reads.
	return result
}

// redactURL returns a URL for an error report, with its password and every query
// value replaced, and its fragment removed. Parameter names are kept.
func redactURL(value *url.URL) string {

	if value == nil {
		return ""
	}

	result := *value
	result.RawQuery = redactQuery(value.Query())
	result.ForceQuery = false
	result.Fragment = ""
	result.RawFragment = ""

	// The username stays, because it says which account was used
	if _, hasPassword := value.User.Password(); hasPassword {
		result.User = url.UserPassword(value.User.Username(), RedactedValue)
	}

	return result.String()
}

// redactQuery returns a query string that names each parameter, in sorted order,
// with its value replaced.
func redactQuery(query url.Values) string {

	names := slices.Sorted(maps.Keys(query))

	for index, name := range names {
		names[index] = url.QueryEscape(name) + "=" + RedactedValue
	}

	return strings.Join(names, "&")
}

// redactURLError returns a copy of a *url.Error with its URL redacted, and any
// other error unchanged. A URL that does not parse is replaced whole.
func redactURLError(err error) error {

	// A type assertion, not errors.As, because only the outermost error can be replaced
	urlError, isURLError := err.(*url.Error)

	if !isURLError || (urlError == nil) {
		return err
	}

	redacted := RedactedValue

	if parsed, parseError := url.Parse(urlError.URL); parseError == nil {
		redacted = redactURL(parsed)
	}

	// The copy keeps Op and Err, so Timeout, Unwrap, and errors.Is still work
	return &url.Error{Op: urlError.Op, URL: redacted, Err: urlError.Err}
}
