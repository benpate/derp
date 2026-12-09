package derp

import (
	"bytes"
	"errors"
	"io"
	"net/http"
	"strconv"
	"time"

	"github.com/benpate/redact"
)

// HTTPError wraps a standard derp.Error, including additional data about a failed HTTP transaction
type HTTPError struct {
	Request  HTTPRequestReport  `json:"request"`           // Details of the HTTP request that failed
	Response HTTPResponseReport `json:"response"`          // Details of the HTTP response that was returned
	Message  string             `json:"message,omitempty"` // Why the transaction failed, when the status line alone does not say

	WrappedValue error `json:"innerError,omitempty"` // An underlying error object used to identify the root cause of this error.
}

// NewHTTPError records a failed transaction. It reads up to 4 KB of the response body and replaces
// response.Body with a reader that replays those bytes first, so the caller still reads it all and closes it.
func NewHTTPError(request *http.Request, response *http.Response) HTTPError {

	result := HTTPError{}

	if request != nil {

		result.Request = HTTPRequestReport{
			Method: request.Method,
			Header: redact.Header(request.Header),
		}

		// A Request is not guaranteed to have a URL, and redact.URL reports a nil one as ""
		result.Request.URL = redact.URL(request.URL)
	}

	if response != nil {

		body, truncated := captureResponseBody(response)

		result.Response = HTTPResponseReport{
			StatusCode:    response.StatusCode,
			Status:        response.Status,
			Header:        redact.Header(response.Header),
			Body:          body,
			BodyTruncated: truncated,
		}
	}

	return result
}

// maxResponseBodyBytes caps how much of a response body is copied into an error report
const maxResponseBodyBytes = 4096

// captureResponseBody copies the first maxResponseBodyBytes of the response body for
// the report, reporting whether more was left behind.
func captureResponseBody(response *http.Response) (string, bool) {

	if response == nil || response.Body == nil {
		return "", false
	}

	original := response.Body

	// RULE: read one byte past the cap. That is what distinguishes a body that ends at
	// exactly the cap from one that was cut off, so the report can say which it was
	// instead of ending mid-sentence and leaving the reader to guess.
	//
	// RULE: a read error is not reported. This is already the error path, the body is
	// best-effort evidence, and the bytes that did arrive are still the most useful
	// thing in the report.
	captured, _ := io.ReadAll(io.LimitReader(original, maxResponseBodyBytes+1))

	// Nothing was consumed, so there is nothing to put back. Leaving the body untouched
	// also preserves whatever error it is holding for its owner to find.
	if len(captured) == 0 {
		return "", false
	}

	// RULE: restore before returning. The body belongs to a live response whose owner
	// may still decode it, and Close must still reach the real body or the underlying
	// connection is never released.
	response.Body = replayBody{
		Reader: io.MultiReader(bytes.NewReader(captured), original),
		Closer: original,
	}

	if len(captured) > maxResponseBodyBytes {
		return string(captured[:maxResponseBodyBytes]), true
	}

	return string(captured), false
}

// replayBody re-serves bytes captured for an error report, keeping Close attached to
// the real body so the connection is still released.
type replayBody struct {
	io.Reader
	io.Closer
}

// WrapHTTPError records a failed transaction as NewHTTPError does, and wraps an existing
// error, redacting the URL of a *url.Error the same way.
func WrapHTTPError(err error, request *http.Request, response *http.Response) HTTPError {

	result := NewHTTPError(request, response)
	result.WrappedValue = redact.URLError(err)

	return result
}

// HTTPRequestReport includes details of a failed HTTP request
type HTTPRequestReport struct {
	URL    string      `json:"url"`    // URL that was requested, with its password and query values redacted
	Method string      `json:"method"` // HTTP method (GET, POST, etc) used to make the request
	Header http.Header `json:"header"` // Headers sent with the request, with credential-bearing values redacted
}

// HTTPResponseReport includes response details of a failed HTTP request
type HTTPResponseReport struct {
	StatusCode    int         `json:"statusCode"`              // Numeric HTTP status code returned by the server
	Status        string      `json:"status"`                  // Human-readable status line returned by the server
	Header        http.Header `json:"header"`                  // Headers returned with the response, with credential-bearing values redacted
	Body          string      `json:"body,omitempty"`          // Up to the first 4KB of the response body, which is usually where the server says what was wrong
	BodyTruncated bool        `json:"bodyTruncated,omitempty"` // TRUE when the body was longer than the cap, so a reader knows it continues
}

// Error implements the Error interface, which allows derp.Error objects to be
// used anywhere a standard error is used.
func (err HTTPError) Error() string {

	// RULE: An explanation wins over the status line.  An HTTPError that decorates a failure
	// the status did not cause -- a 200 whose body could not be decoded -- would otherwise
	// explain itself as "200 OK", and RootMessage would carry that to every consumer.
	if err.Message != "" {
		return err.Message
	}

	// For an ordinary status failure, the status line IS the reason
	return err.Response.Status
}

// GetErrorCode returns the error Code embedded in this Error.
func (err HTTPError) GetErrorCode() int {
	return err.Response.StatusCode
}

// GetMessage returns the explanation given for this failure, or the response's status line when there is none.
func (err HTTPError) GetMessage() string {
	return err.Error()
}

// GetDetails returns the request report and the response report, in that order.
func (err HTTPError) GetDetails() []any {
	return []any{err.Request, err.Response}
}

// Unwrap returns the inner error wrapped by this HTTPError.
func (err HTTPError) Unwrap() error {
	return err.WrappedValue
}

/******************************************
 * HTTP-Specific Helper Methods
 *****************************************/

// GetRetryAfter returns how long to wait before trying again, as ParseRetryAfter reads it
// from the response headers: the wait they name, or one minute when they name none.
func (err HTTPError) GetRetryAfter() time.Duration {
	return ParseRetryAfter(err.Response.Header)
}

// ParseRetryAfter returns how long to wait before trying again: the wait that the headers name,
// or one minute when they name none, as RetryAfter does for an error.  It is never over 24 hours.
func ParseRetryAfter(header http.Header) time.Duration {

	if wait := namedRetryAfterHeader(header); wait > 0 {
		return wait
	}

	// RULE: The same default as RetryAfter, and for a wait of zero too, so that a host
	// that always answers "retry now" cannot make its caller spin.
	return defaultRetryAfter
}

// namedRetryAfterHeader returns the wait named by `Retry-After`, `X-Ratelimit-Reset`, or `X-Rate-Limit-Reset`,
// or zero when no header names one.  The headers are not trusted, so the result is never over 24 hours.
// https://developer.mozilla.org/en-US/docs/Web/HTTP/Reference/Status/429
func namedRetryAfterHeader(header http.Header) time.Duration {

	// List of headers that might contain retry-after information
	headers := []string{
		"Retry-After",        // https://developer.mozilla.org/en-US/docs/Web/HTTP/Reference/Headers/Retry-After
		"X-Ratelimit-Reset",  // https://www.ietf.org/archive/id/draft-polli-ratelimit-headers-02.html
		"X-Rate-Limit-Reset", // Some APIs use this variation
	}

	// Try each header in the list
	for _, name := range headers {

		// Get the header value
		value := header.Get(name)

		// If the header is empty, then skip
		if value == "" {
			continue
		}

		// Integers represent the number of seconds to wait, or a Unix time.  A number that
		// is out of range is parsed as the nearest limit, so it is bounded like any other.
		seconds, parseError := strconv.ParseInt(value, 10, 64)

		if (parseError == nil) || errors.Is(parseError, strconv.ErrRange) {
			return retryAfterSeconds(seconds, time.Now())
		}

		// RFC3339 timestamps represent the time when the rate limit resets
		if resetAt, parseError := time.Parse(time.RFC3339, value); parseError == nil {
			return boundRetryAfter(time.Until(resetAt))
		}

		// RFC1123 timestamps represent the time when the rate limit resets
		if resetAt, parseError := time.Parse(time.RFC1123, value); parseError == nil {
			return boundRetryAfter(time.Until(resetAt))
		}

		// Last resort: the remaining legal HTTP-date formats (RFC850 and asctime), which
		// RFC9110 requires recipients to accept.
		// https://www.rfc-editor.org/rfc/rfc9110.html#name-date-time-formats
		if resetAt, parseError := http.ParseTime(value); parseError == nil {
			return boundRetryAfter(time.Until(resetAt))
		}
	}

	// No header names a wait
	return 0
}

// retryAfterSeconds converts a number from a header into a wait between zero and maxRetryAfter.
// The comparisons are made in whole seconds, so that no value can overflow a time.Duration.
func retryAfterSeconds(seconds int64, now time.Time) time.Duration {

	// A number too large to be a wait is a Unix time, as GitHub sends in X-Ratelimit-Reset
	if seconds > retryAfterEpochSeconds {
		seconds -= now.Unix()
	}

	// A deadline that has already passed means the limit has reset, so wait no longer.
	if seconds <= 0 {
		return 0
	}

	if seconds >= int64(maxRetryAfter/time.Second) {
		return maxRetryAfter
	}

	return time.Duration(seconds) * time.Second
}

// boundRetryAfter limits a wait to the range from zero to maxRetryAfter.
func boundRetryAfter(duration time.Duration) time.Duration {

	// A deadline that has already passed means the limit has reset, so wait no longer.
	if duration < 0 {
		return 0
	}

	return min(duration, maxRetryAfter)
}
