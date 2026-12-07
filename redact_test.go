package derp

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/stretchr/testify/require"
)

// TestNewHTTPError_RedactsCredentials confirms a recorded transaction carries no
// credential from either side of the exchange
func TestNewHTTPError_RedactsCredentials(t *testing.T) {

	// A recorded error outlives the transaction: it is wrapped, returned, serialized,
	// and written to a log. A credential that reaches that far has been published.

	request := httptest.NewRequest(http.MethodGet, "https://example.com/api", nil)
	request.Header.Set("Authorization", "Bearer super-secret-token")
	request.Header.Set("Cookie", "session=super-secret-cookie")
	request.Header.Set("Proxy-Authorization", "Basic super-secret-proxy")
	request.Header.Set("X-Api-Key", "super-secret-apikey")
	request.Header.Set("Accept", "application/json")

	response := &http.Response{
		StatusCode: http.StatusUnauthorized,
		Status:     "401 Unauthorized",
		Header:     http.Header{},
	}

	response.Header.Set("Set-Cookie", "session=super-secret-reply")
	response.Header.Set("Content-Type", "application/json")

	err := NewHTTPError(request, response)

	serialized, marshalError := json.Marshal(err)
	require.NoError(t, marshalError)

	require.NotContains(t, string(serialized), "super-secret", "no credential may survive into a recorded error")

	// Headers that carry no credential are still worth having in a report
	require.Equal(t, "application/json", err.Request.Header.Get("Accept"))
	require.Equal(t, "application/json", err.Response.Header.Get("Content-Type"))

	// The redaction is visible rather than silent, so a reader knows a value was sent
	require.Equal(t, RedactedValue, err.Request.Header.Get("Authorization"))
	require.Equal(t, RedactedValue, err.Response.Header.Get("Set-Cookie"))
}

// TestNewHTTPError_DoesNotMutateTheRequest guards the copy that keeps redaction from
// breaking the transaction it is describing
func TestNewHTTPError_DoesNotMutateTheRequest(t *testing.T) {

	// remote builds an HTTPError from a live *http.Request, and a redirect or a retry
	// reuses it. Redacting in place would strip the credential from the request itself.

	request := httptest.NewRequest(http.MethodGet, "https://example.com/api", nil)
	request.Header.Set("Authorization", "Bearer still-needed")

	response := &http.Response{StatusCode: http.StatusUnauthorized, Header: http.Header{}}
	response.Header.Set("Set-Cookie", "session=still-needed")

	_ = NewHTTPError(request, response)

	require.Equal(t, "Bearer still-needed", request.Header.Get("Authorization"))
	require.Equal(t, "session=still-needed", response.Header.Get("Set-Cookie"))
}

// TestNewHTTPError_RedactionIsCaseInsensitive confirms a header named in any casing
// is still redacted
func TestNewHTTPError_RedactionIsCaseInsensitive(t *testing.T) {

	// http.Header canonicalizes on Set, but a Header built by hand (or decoded) may not,
	// so the lookup canonicalizes rather than trusting the map's keys.
	request := httptest.NewRequest(http.MethodGet, "https://example.com/api", nil)
	request.Header["authorization"] = []string{"Bearer lowercase-secret"}

	err := NewHTTPError(request, nil)

	serialized, marshalError := json.Marshal(err)

	require.NoError(t, marshalError)
	require.NotContains(t, string(serialized), "lowercase-secret")
}

// TestNewHTTPError_AbsentHeadersAreNotInvented confirms redaction does not add a header
// that was never sent
func TestNewHTTPError_AbsentHeadersAreNotInvented(t *testing.T) {

	// Writing "[REDACTED]" for a header nobody sent would report a credential that does
	// not exist, and send the next reader looking for it.
	request := httptest.NewRequest(http.MethodGet, "https://example.com/api", nil)

	err := NewHTTPError(request, nil)

	require.Empty(t, err.Request.Header.Get("Authorization"))
	require.Empty(t, err.Request.Header.Get("Cookie"))
}

// TestNewHTTPError_NilRequestAndResponse confirms the redactor tolerates a transaction
// that never got started
func TestNewHTTPError_NilRequestAndResponse(t *testing.T) {
	err := NewHTTPError(nil, nil)
	require.Equal(t, 0, err.Response.StatusCode)
}

// TestIsSensitiveHeader covers the predicate that callers use when they format their
// own output instead of handing derp a map
func TestIsSensitiveHeader(t *testing.T) {

	// A caller printing headers by hand cannot use RedactHeader, so the decision has to
	// be reachable on its own -- otherwise that caller writes a second list that drifts.
	require.True(t, IsSensitiveHeader("Authorization"))
	require.True(t, IsSensitiveHeader("Cookie"))
	require.True(t, IsSensitiveHeader("Proxy-Authorization"))
	require.True(t, IsSensitiveHeader("Set-Cookie"))
	require.True(t, IsSensitiveHeader("Signature"))
	require.True(t, IsSensitiveHeader("X-Api-Key"))

	require.False(t, IsSensitiveHeader("Accept"))
	require.False(t, IsSensitiveHeader("Content-Type"))
	require.False(t, IsSensitiveHeader("User-Agent"))
}

// TestIsSensitiveHeader_Canonicalizes confirms the predicate agrees with RedactHeader
// about casing
func TestIsSensitiveHeader_Canonicalizes(t *testing.T) {

	// RedactHeader canonicalizes before looking up, so a predicate that did not would
	// disagree with it on exactly the hand-built headers that motivated the rule.
	require.True(t, IsSensitiveHeader("authorization"))
	require.True(t, IsSensitiveHeader("AUTHORIZATION"))
	require.True(t, IsSensitiveHeader("set-cookie"))
}

// TestRedactHeader_RedactsSignature pins the entry added for BUG-64
func TestRedactHeader_RedactsSignature(t *testing.T) {

	// An HTTP Signature is not a bearer credential, but it is long, high-entropy, and
	// of no diagnostic value beyond its presence.
	header := http.Header{}
	header.Set("Signature", `keyId="https://example.com/actor#main-key",signature="AAAA-very-long-base64"`)

	result := RedactHeader(header)

	require.Equal(t, RedactedValue, result.Get("Signature"))
	require.NotContains(t, result.Get("Signature"), "AAAA-very-long-base64")
}

// TestRedactURL covers each part of a URL that can contain a credential
func TestRedactURL(t *testing.T) {

	tests := []struct {
		name     string
		value    string
		expected string
	}{
		{"no query", "https://example.com/path", "https://example.com/path"},
		{"query values", "https://example.com/v1/geocode/search?apiKey=SECRET&text=123+Main+St", "https://example.com/v1/geocode/search?apiKey=[REDACTED]&text=[REDACTED]"},
		{"sorted names", "https://example.com/?z=SECRET&a=SECRET", "https://example.com/?a=[REDACTED]&z=[REDACTED]"},
		{"repeated name", "https://example.com/?key=SECRET&key=SECRET", "https://example.com/?key=[REDACTED]"},
		{"empty value", "https://example.com/?debug", "https://example.com/?debug=[REDACTED]"},
		{"escaped name", "https://example.com/?a%20b=SECRET", "https://example.com/?a+b=[REDACTED]"},
		{"malformed pair", "https://example.com/?good=SECRET&bad=%zzSECRET", "https://example.com/?good=[REDACTED]"},
		{"semicolon", "https://example.com/?a=SECRET;b=SECRET", "https://example.com/"},
		{"empty query", "https://example.com/x?", "https://example.com/x"},
		{"password", "https://user:SECRET@example.com/x", "https://user:%5BREDACTED%5D@example.com/x"},
		{"user without password", "https://user@example.com/x", "https://user@example.com/x"},
		{"fragment", "https://example.com/callback#access_token=SECRET", "https://example.com/callback"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			value, parseError := url.Parse(test.value)
			require.NoError(t, parseError)
			require.Equal(t, test.expected, redactURL(value))
		})
	}

	require.Empty(t, redactURL(nil))
}

// TestNewHTTPError_RedactsURL confirms the recorded URL keeps no credential, and the
// caller's URL is unchanged
func TestNewHTTPError_RedactsURL(t *testing.T) {

	request := httptest.NewRequest(http.MethodGet, "https://user:SECRET-PASSWORD@example.com/search?apiKey=SECRET-KEY#SECRET-FRAGMENT", nil)
	original := request.URL.String()

	err := NewHTTPError(request, nil)

	require.NotContains(t, Serialize(err), "SECRET")
	require.Equal(t, "https://user:%5BREDACTED%5D@example.com/search?apiKey=[REDACTED]", err.Request.URL)
	require.Equal(t, original, request.URL.String())
}

// TestWrapHTTPError_RedactsURLError confirms a transport failure's URL is redacted,
// and the copy still answers errors.As, errors.Is, and Timeout
func TestWrapHTTPError_RedactsURLError(t *testing.T) {

	original := &url.Error{Op: "Get", URL: "https://example.com/search?apiKey=SECRET-KEY", Err: context.DeadlineExceeded}

	err := Wrap(WrapHTTPError(original, nil, nil), "location", "Sending HTTP request")

	require.NotContains(t, Serialize(err), "SECRET")
	require.ErrorIs(t, err, context.DeadlineExceeded)

	var urlError *url.Error
	require.ErrorAs(t, err, &urlError)
	require.NotNil(t, urlError)
	require.Equal(t, "https://example.com/search?apiKey=[REDACTED]", urlError.URL)
	require.Equal(t, "Get", urlError.Op)
	require.True(t, urlError.Timeout())

	// The caller's error is copied, not changed
	require.Equal(t, "https://example.com/search?apiKey=SECRET-KEY", original.URL)
}

// TestWrapHTTPError_RedactsClientError confirms the redaction with the error that
// http.Client returns when a server cannot be reached
func TestWrapHTTPError_RedactsClientError(t *testing.T) {

	server := httptest.NewServer(http.NotFoundHandler())
	server.Close()

	request, requestError := http.NewRequestWithContext(t.Context(), http.MethodGet, server.URL+"/search?apiKey=SECRET-KEY", nil)
	require.NoError(t, requestError)

	response, clientError := server.Client().Do(request)

	if response != nil {
		require.NoError(t, response.Body.Close())
	}

	require.Error(t, clientError)

	err := WrapHTTPError(clientError, request, response)

	require.NotContains(t, Serialize(err), "SECRET")
	require.NotContains(t, err.Error(), "SECRET")
}

// TestRedactURLError_Unparseable confirms a URL that does not parse is replaced whole
func TestRedactURLError_Unparseable(t *testing.T) {

	original := &url.Error{Op: "parse", URL: "://example.com/?apiKey=SECRET", Err: errors.New("missing protocol scheme")}

	var urlError *url.Error
	require.ErrorAs(t, redactURLError(original), &urlError)
	require.NotNil(t, urlError)
	require.Equal(t, RedactedValue, urlError.URL)
}

// TestRedactURLError_OtherErrors confirms every other error, including a nil
// *url.Error, is returned unchanged
func TestRedactURLError_OtherErrors(t *testing.T) {

	plain := errors.New("plain")
	require.Equal(t, plain, redactURLError(plain))

	require.Nil(t, redactURLError(nil))

	var nilURLError *url.Error
	require.Equal(t, error(nilURLError), redactURLError(nilURLError))
}

// TestRedactHeader_NilHeader confirms the exported entry point tolerates a nil map
func TestRedactHeader_NilHeader(t *testing.T) {

	// Now that this is exported, it is reachable from callers that never went through
	// NewHTTPError and may hold a nil Header.
	require.NotPanics(t, func() {
		require.Nil(t, RedactHeader(nil))
	})
}
