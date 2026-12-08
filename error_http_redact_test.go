package derp

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/benpate/redact"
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
	require.Equal(t, redact.Placeholder, err.Request.Header.Get("Authorization"))
	require.Equal(t, redact.Placeholder, err.Response.Header.Get("Set-Cookie"))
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

	// Writing a placeholder for a header nobody sent would report a credential that does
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

// TestNewHTTPError_RedactsURL confirms the recorded URL keeps no credential, and the
// caller's URL is unchanged
func TestNewHTTPError_RedactsURL(t *testing.T) {

	request := httptest.NewRequest(http.MethodGet, "https://user:SECRET-PASSWORD@example.com/search?apiKey=SECRET-KEY#SECRET-FRAGMENT", nil)
	original := request.URL.String()

	err := NewHTTPError(request, nil)

	require.NotContains(t, Serialize(err), "SECRET")
	require.Equal(t, "https://user:REDACTED@example.com/search?apiKey=REDACTED", err.Request.URL)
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
	require.Equal(t, "https://example.com/search?apiKey=REDACTED", urlError.URL)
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

// TestWrapHTTPError_UnparseableURL confirms a *url.Error whose URL does not parse has it replaced whole
func TestWrapHTTPError_UnparseableURL(t *testing.T) {

	original := &url.Error{Op: "parse", URL: "://example.com/?apiKey=SECRET", Err: errors.New("missing protocol scheme")}

	var urlError *url.Error
	require.ErrorAs(t, WrapHTTPError(original, nil, nil), &urlError)
	require.NotNil(t, urlError)
	require.Equal(t, redact.Placeholder, urlError.URL)
}

// TestWrapHTTPError_OtherErrors confirms every other error, including a nil *url.Error, is wrapped unchanged
func TestWrapHTTPError_OtherErrors(t *testing.T) {

	plain := errors.New("plain")
	require.Equal(t, plain, WrapHTTPError(plain, nil, nil).WrappedValue)

	require.Nil(t, WrapHTTPError(nil, nil, nil).WrappedValue)

	var nilURLError *url.Error
	require.Equal(t, error(nilURLError), WrapHTTPError(nilURLError, nil, nil).WrappedValue)
}
