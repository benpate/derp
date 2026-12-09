package derp

import (
	"errors"
	"net/http"
	"strconv"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestHTTPRetry_RetryAfterSeconds(t *testing.T) {

	httpError := HTTPError{
		Response: HTTPResponseReport{
			StatusCode: 429,
			Header: http.Header{
				"Retry-After": []string{"120"},
			},
		},
	}

	require.Equal(t, time.Duration(120)*time.Second, httpError.GetRetryAfter().Truncate(time.Second))
}

func TestHTTPRetry_RateLimitSeconds(t *testing.T) {

	httpError := HTTPError{
		Response: HTTPResponseReport{
			StatusCode: 429,
			Header: http.Header{
				"X-Ratelimit-Reset": []string{"120"},
			},
		},
	}

	require.Equal(t, time.Duration(120)*time.Second, httpError.GetRetryAfter().Truncate(time.Second))
}
func TestHTTPRetry_Rate_LimitSeconds(t *testing.T) {

	httpError := HTTPError{
		Response: HTTPResponseReport{
			StatusCode: 429,
			Header: http.Header{
				"X-Rate-Limit-Reset": []string{"120"},
			},
		},
	}

	require.Equal(t, time.Duration(120)*time.Second, httpError.GetRetryAfter().Truncate(time.Second))
}

func TestHTTPRetry_RetryAfterTimestamp(t *testing.T) {

	timestamp := time.Now().Add(121 * time.Second).Format(time.RFC3339)

	httpError := HTTPError{
		Response: HTTPResponseReport{
			StatusCode: 429,
			Header: http.Header{
				"Retry-After": []string{timestamp},
			},
		},
	}

	require.Equal(t, time.Duration(120)*time.Second, httpError.GetRetryAfter().Truncate(time.Second))
}

func TestHTTPRetry_RateLimitTimestamp(t *testing.T) {

	timestamp := time.Now().Add(121 * time.Second).Format(time.RFC3339)

	httpError := HTTPError{
		Response: HTTPResponseReport{
			StatusCode: 429,
			Header: http.Header{
				"X-Ratelimit-Reset": []string{timestamp},
			},
		},
	}

	require.Equal(t, time.Duration(120)*time.Second, httpError.GetRetryAfter().Truncate(time.Second))
}

func TestHTTPRetry_Rate_LimitTimestamp(t *testing.T) {

	timestamp := time.Now().Add(121 * time.Second).Format(time.RFC3339)

	httpError := HTTPError{
		Response: HTTPResponseReport{
			StatusCode: 429,
			Header: http.Header{
				"X-Rate-Limit-Reset": []string{timestamp},
			},
		},
	}

	require.Equal(t, time.Duration(120)*time.Second, httpError.GetRetryAfter().Truncate(time.Second))
}

func TestHTTPRetry_RetryAfterWrapped(t *testing.T) {

	err := Error{
		WrappedValue: HTTPError{
			Response: HTTPResponseReport{
				StatusCode: 429,
				Header: http.Header{
					"Retry-After": []string{"120"},
				},
			},
		},
	}

	require.Equal(t, time.Duration(120)*time.Second, err.GetRetryAfter())
}

func TestHTTPRetry_RetryAfterWrappedGlobalFunc(t *testing.T) {

	err := Error{
		Code: 429,
		WrappedValue: HTTPError{
			Response: HTTPResponseReport{
				StatusCode: 429,
				Header: http.Header{
					"Retry-After": []string{"120"},
				},
			},
		},
	}

	ok, replyAfter := IsTooManyRequests(err)

	require.True(t, ok)
	require.Equal(t, time.Duration(120)*time.Second, replyAfter.Truncate(time.Second))
}

func TestNewHTTPError(t *testing.T) {

	// nil request and response produce an empty (but usable) HTTPError
	{
		err := NewHTTPError(nil, nil)
		require.Equal(t, "", err.Request.URL)
		require.Equal(t, 0, err.Response.StatusCode)
	}

	// a populated request and response are copied into the report
	{
		request, newErr := http.NewRequest(http.MethodGet, "https://example.com/path", nil)
		require.NoError(t, newErr)

		response := &http.Response{
			StatusCode: 404,
			Status:     "404 Not Found",
			Header:     http.Header{"Content-Type": []string{"text/plain"}},
		}

		err := NewHTTPError(request, response)

		require.Equal(t, "https://example.com/path", err.Request.URL)
		require.Equal(t, http.MethodGet, err.Request.Method)
		require.Equal(t, 404, err.Response.StatusCode)
		require.Equal(t, "404 Not Found", err.Response.Status)
		require.Equal(t, "text/plain", err.Response.Header.Get("Content-Type"))
	}
}

func TestWrapHTTPError(t *testing.T) {

	inner := errors.New("inner error")
	response := &http.Response{StatusCode: 500, Status: "500 Internal Server Error"}

	err := WrapHTTPError(inner, nil, response)

	require.Equal(t, inner, err.WrappedValue)
	require.Equal(t, inner, err.Unwrap())
}

func TestHTTPError_Interface(t *testing.T) {

	err := HTTPError{
		Response: HTTPResponseReport{
			StatusCode: 404,
			Status:     "404 Not Found",
		},
		WrappedValue: errors.New("inner error"),
	}

	require.Equal(t, "404 Not Found", err.Error())
	require.Equal(t, 404, err.GetErrorCode())
	require.Equal(t, "inner error", err.Unwrap().Error())
}

func TestHTTPError_GetRetryAfter_Default(t *testing.T) {

	// With no recognized headers, GetRetryAfter and RetryAfter both give the default.
	err := HTTPError{
		Response: HTTPResponseReport{StatusCode: 429},
	}
	require.Equal(t, time.Minute, err.GetRetryAfter())
	require.Equal(t, time.Minute, RetryAfter(err))
}

func TestHTTPError_GetRetryAfter_InvalidValue(t *testing.T) {

	// A header value that is neither an integer nor a timestamp is ignored,
	// so GetRetryAfter and RetryAfter both give the default.
	err := HTTPError{
		Response: HTTPResponseReport{
			StatusCode: 429,
			Header:     http.Header{"Retry-After": []string{"not-a-number"}},
		},
	}
	require.Equal(t, time.Minute, err.GetRetryAfter())
	require.Equal(t, time.Minute, RetryAfter(err))
}

func TestHTTPError_GetRetryAfter_RFC1123(t *testing.T) {

	timestamp := time.Now().Add(121 * time.Second).Format(time.RFC1123)

	err := HTTPError{
		Response: HTTPResponseReport{
			StatusCode: 429,
			Header:     http.Header{"Retry-After": []string{timestamp}},
		},
	}
	require.Equal(t, 120*time.Second, err.GetRetryAfter().Truncate(time.Second))
}

// TestNewHTTPError_NoURL confirms that a Request with no URL is reported with
// an empty URL string, rather than dereferencing the nil URL.
func TestNewHTTPError_NoURL(t *testing.T) {

	request := &http.Request{Method: http.MethodGet}

	var result HTTPError
	require.NotPanics(t, func() {
		result = NewHTTPError(request, nil)
	})

	require.Equal(t, "", result.Request.URL)
	require.Equal(t, http.MethodGet, result.Request.Method)
}

// TestNewHTTPError_NilBoth confirms that a nil request AND a nil response
// produce an empty (but usable) HTTPError.
func TestNewHTTPError_NilBoth(t *testing.T) {

	result := NewHTTPError(nil, nil)

	require.Equal(t, "", result.Request.URL)
	require.Equal(t, "", result.Response.Status)
	require.Equal(t, 0, result.GetErrorCode())
	require.Equal(t, time.Minute, result.GetRetryAfter())
	require.Nil(t, result.Unwrap())
}

// FuzzGetRetryAfter feeds arbitrary, untrusted Retry-After header values to the parser.
// The contract under fuzzing is that parsing must never panic, and must never report a
// negative wait, no matter how malformed the input.
func FuzzGetRetryAfter(f *testing.F) {

	// Seed the corpus with values that exercise each parsing branch.
	f.Add("120")                           // integer seconds
	f.Add(time.Now().Format(time.RFC3339)) // RFC3339 timestamp
	f.Add(time.Now().Format(time.RFC1123)) // RFC1123 timestamp
	f.Add("not-a-number")                  // unparseable
	f.Add("")                              // empty
	f.Add("-1")                            // negative integer

	f.Fuzz(func(t *testing.T, value string) {
		httpError := HTTPError{
			Response: HTTPResponseReport{
				Header: http.Header{"Retry-After": []string{value}},
			},
		}

		// RULE: A retry-after duration is a wait, and a wait is never negative.
		// (a panic inside GetRetryAfter also fails the fuzz test automatically)
		if result := httpError.GetRetryAfter(); result < 0 {
			t.Fatalf("negative retry-after %v from header value %q", result, value)
		}
	})
}

// TestHTTPError_GetRetryAfter_NegativeSeconds confirms that a negative delay-seconds
// value is read as no wait, instead of reporting a wait that runs backwards.
func TestHTTPError_GetRetryAfter_NegativeSeconds(t *testing.T) {

	err := HTTPError{
		Response: HTTPResponseReport{
			Header: http.Header{"Retry-After": []string{"-30"}},
		},
	}

	require.Equal(t, time.Duration(0), namedRetryAfterHeader(err.Response.Header))
	require.Equal(t, defaultRetryAfter, err.GetRetryAfter())
}

// TestHTTPError_GetRetryAfter_ExpiredTimestamp confirms that a reset time in the past
// is read as no wait, because the rate limit has already reset.
func TestHTTPError_GetRetryAfter_ExpiredTimestamp(t *testing.T) {

	timestamp := time.Now().Add(-1 * time.Hour).Format(time.RFC3339)

	err := HTTPError{
		Response: HTTPResponseReport{
			Header: http.Header{"Retry-After": []string{timestamp}},
		},
	}

	require.Equal(t, time.Duration(0), namedRetryAfterHeader(err.Response.Header))
	require.Equal(t, defaultRetryAfter, err.GetRetryAfter())
}

// TestHTTPError_GetRetryAfter_RFC850 confirms that RFC850 dates -- one of the three
// HTTP-date formats that RFC9110 requires recipients to accept -- are parsed.
func TestHTTPError_GetRetryAfter_RFC850(t *testing.T) {

	timestamp := time.Now().UTC().Add(121 * time.Second).Format(time.RFC850)

	err := HTTPError{
		Response: HTTPResponseReport{
			Header: http.Header{"Retry-After": []string{timestamp}},
		},
	}

	require.Equal(t, 120*time.Second, err.GetRetryAfter().Truncate(time.Second))
}

// TestHTTPError_GetRetryAfter_ANSIC confirms that asctime dates -- one of the three
// HTTP-date formats that RFC9110 requires recipients to accept -- are parsed.
func TestHTTPError_GetRetryAfter_ANSIC(t *testing.T) {

	timestamp := time.Now().UTC().Add(121 * time.Second).Format(time.ANSIC)

	err := HTTPError{
		Response: HTTPResponseReport{
			Header: http.Header{"Retry-After": []string{timestamp}},
		},
	}

	require.Equal(t, 120*time.Second, err.GetRetryAfter().Truncate(time.Second))
}

// TestNamedRetryAfterHeader_Bounded verifies that no header value produces a wait outside zero to 24 hours.
func TestNamedRetryAfterHeader_Bounded(t *testing.T) {

	now := time.Now().Unix()
	epoch := func(offset int64) string { return strconv.FormatInt(now+offset, 10) }

	tests := []struct {
		name     string
		header   string
		value    string
		expected time.Duration
	}{
		{"one second under the maximum", "Retry-After", "86399", 86399 * time.Second},
		{"the maximum", "Retry-After", "86400", maxRetryAfter},
		{"one second over the maximum", "Retry-After", "86401", maxRetryAfter},
		{"246 years of seconds", "Retry-After", "7776000000", maxRetryAfter},
		{"the largest count that is not a Unix time", "Retry-After", "315360000", maxRetryAfter},
		{"a Unix time in 1980 has passed", "Retry-After", "315360001", 0},
		{"overflows a Duration", "Retry-After", "99999999999999", maxRetryAfter},
		{"overflows a Duration to a negative", "Retry-After", "9223372037", maxRetryAfter},
		{"the largest int64", "Retry-After", "9223372036854775807", maxRetryAfter},
		{"larger than an int64", "Retry-After", "99999999999999999999999", maxRetryAfter},
		{"smaller than an int64", "Retry-After", "-99999999999999999999999", 0},
		{"a Unix time two minutes ahead", "X-Ratelimit-Reset", epoch(121), 120 * time.Second},
		{"a Unix time that has passed", "X-Ratelimit-Reset", epoch(-60), 0},
		{"a Unix time 57 years ahead", "X-Rate-Limit-Reset", epoch(1796500000), maxRetryAfter},
		{"an HTTP date in the year 9999", "Retry-After", "Fri, 31 Dec 9999 23:59:59 GMT", maxRetryAfter},
		{"an RFC3339 date in the year 9999", "X-Ratelimit-Reset", "9999-12-31T23:59:59Z", maxRetryAfter},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {

			httpError := HTTPError{
				Response: HTTPResponseReport{
					StatusCode: 429,
					Header:     http.Header{test.header: []string{test.value}},
				},
			}

			actual := namedRetryAfterHeader(httpError.Response.Header)

			// A Unix time is measured against the clock, so allow the test two seconds to run
			require.InDelta(t, test.expected.Seconds(), actual.Seconds(), 2)
			require.GreaterOrEqual(t, actual, time.Duration(0))
			require.LessOrEqual(t, actual, maxRetryAfter)
		})
	}
}

// TestIsTooManyRequests_Bounded verifies that the wait a caller receives is bounded too.
func TestIsTooManyRequests_Bounded(t *testing.T) {

	httpError := HTTPError{
		Response: HTTPResponseReport{
			StatusCode: 429,
			Header:     http.Header{"Retry-After": []string{"7776000000"}},
		},
	}

	isTooMany, wait := IsTooManyRequests(Wrap(httpError, "location", "message"))
	require.True(t, isTooMany)
	require.Equal(t, maxRetryAfter, wait)
}

// TestHTTPError_GetMessage confirms that Message reads an HTTPError the way Error does:
// the explanation when there is one, and the status line otherwise.
func TestHTTPError_GetMessage(t *testing.T) {

	statusOnly := HTTPError{Response: HTTPResponseReport{StatusCode: 404, Status: "404 Not Found"}}
	require.Equal(t, "404 Not Found", statusOnly.GetMessage())
	require.Equal(t, "404 Not Found", Message(statusOnly))

	explained := HTTPError{Message: "Body could not be decoded", Response: HTTPResponseReport{StatusCode: 200, Status: "200 OK"}}
	require.Equal(t, "Body could not be decoded", explained.GetMessage())
	require.Equal(t, "Body could not be decoded", Message(explained))
}

// TestHTTPError_GetDetails confirms that Details returns the request and response reports, in that order.
func TestHTTPError_GetDetails(t *testing.T) {

	err := HTTPError{
		Request:  HTTPRequestReport{Method: "GET", URL: "https://example.com/path"},
		Response: HTTPResponseReport{StatusCode: 502, Status: "502 Bad Gateway"},
	}

	details := Details(err)
	require.Len(t, details, 2)
	require.Equal(t, err.Request, details[0])
	require.Equal(t, err.Response, details[1])
}

// TestParseRetryAfter confirms that the header parser is usable without building an HTTPError,
// and that it gives the same default as RetryAfter when the headers name no wait.
func TestParseRetryAfter(t *testing.T) {

	// no headers at all, including a nil map
	require.Equal(t, defaultRetryAfter, ParseRetryAfter(nil))
	require.Equal(t, defaultRetryAfter, ParseRetryAfter(http.Header{}))

	// a count of seconds
	require.Equal(t, 30*time.Second, ParseRetryAfter(http.Header{"Retry-After": []string{"30"}}))

	// the first header in the list wins
	both := http.Header{"Retry-After": []string{"30"}, "X-Ratelimit-Reset": []string{"90"}}
	require.Equal(t, 30*time.Second, ParseRetryAfter(both))

	// a value that cannot be read names no wait, and neither does a wait of zero
	require.Equal(t, defaultRetryAfter, ParseRetryAfter(http.Header{"Retry-After": []string{"soon"}}))
	require.Equal(t, defaultRetryAfter, ParseRetryAfter(http.Header{"Retry-After": []string{"0"}}))

	// the same headers give the same wait through an error
	none := HTTPError{Response: HTTPResponseReport{StatusCode: 429}}
	require.Equal(t, ParseRetryAfter(none.Response.Header), RetryAfter(none))

	// the result is bounded
	require.Equal(t, maxRetryAfter, ParseRetryAfter(http.Header{"Retry-After": []string{"999999"}}))
}
