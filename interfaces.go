package derp

import "time"

// DetailsGetter interface wraps the GetDetails method, which returns a list of details about the error
type DetailsGetter interface {
	// GetDetails returns a list of details about the error.
	GetDetails() []any
}

// ErrorCodeGetter interface wraps the GetErrorCode method, which returns a numeric, application-specific code that references this error
type ErrorCodeGetter interface {

	// GetErrorCode returns a numeric, application-specific code that references this error.
	// HTTP status codes are recommended, but not required
	GetErrorCode() int
}

// LocationGetter interface wraps the GetLocation method, which returns the location of the error
type LocationGetter interface {
	// GetLocation returns the location of the error in the source code.
	GetLocation() string
}

// MessageGetter interface wraps the GetMessage method, which returns a human-friendly string representation of the error
type MessageGetter interface {

	// GetMessage returns a human-friendly string representation of the error.
	GetMessage() string
}

// RetryAfterGetter interface wraps the GetRetryAfter method, which returns how long to wait before retrying the operation that caused this error
type RetryAfterGetter interface {
	// GetRetryAfter returns how long to wait before retrying the operation that caused this error.
	// Zero means that the error names no wait, and RetryAfter then gives its default.
	GetRetryAfter() time.Duration
}

// URLGetter interface wraps the GetURL method, which returns a URL to a web page with more information about this error
type URLGetter interface {
	// GetURL returns a URL to a web page with more information about this error.
	GetURL() string
}

// TimestampGetter interface wraps the GetTimestamp method, which returns the time when this error was created
type TimestampGetter interface {
	// GetTimestamp returns the Unix time (in seconds) when this error was created.
	GetTimestamp() int64
}

// timeoutReporter wraps the Timeout method that the standard library's network, context, and
// deadline errors use to say that an operation ran out of time
type timeoutReporter interface {

	// Timeout returns TRUE if the error was caused by a timeout
	Timeout() bool
}
