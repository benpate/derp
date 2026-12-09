package derp

import "time"

// Error represents a runtime error: a numeric code, a location, a message, and an optional wrapped error.
// It is not comparable. Using == on two Errors panics, so test an error with errors.Is or the Is functions.
type Error struct {
	Code         int           `json:"code"`                 // HTTP status code to report to the client.
	Location     string        `json:"location"`             // Function name (or other location description) of where the error occurred
	Message      string        `json:"message"`              // Primary (top-level) error message for this error
	URL          string        `json:"url,omitempty"`        // URL to a web page with more information about this error
	Details      []any         `json:"details,omitempty"`    // Additional information, such as the arguments of the function that failed.  An Option passed as a detail is applied, not stored.
	RetryAfter   time.Duration `json:"retryAfter,omitempty"` // How long to wait before trying again, in nanoseconds.  Zero means that this error names no wait.
	Timestamp    int64         `json:"timestamp"`            // Unix Epoch timestamp of the date/time when this error was created
	WrappedValue error         `json:"innerError,omitempty"` // An underlying error object used to identify the root cause of this error.
}

// IsZero returns true if this Error is empty / uninitialized
func (err Error) IsZero() bool {
	if err.Code != 0 {
		return false
	}

	if err.Location != "" {
		return false
	}

	if err.Message != "" {
		return false
	}

	if err.WrappedValue != nil {
		return false
	}

	if err.URL != "" {
		return false
	}

	if err.RetryAfter != 0 {
		return false
	}

	if len(err.Details) > 0 {
		return false
	}

	return true
}

// Error implements the error interface.  It returns the location and the message for a person
// to read; the format may change, so read the parts with Location and Message instead of parsing it.
func (err Error) Error() string {
	return err.Location + ": " + err.Message
}

// GetErrorCode returns the error Code embedded in this Error.
func (err Error) GetErrorCode() int {
	return err.Code
}

// GetLocation returns the error Location embedded in this Error.
func (err Error) GetLocation() string {
	return err.Location
}

// GetMessage returns the error Message embedded in this Error.
func (err Error) GetMessage() string {
	return err.Message
}

// GetRetryAfter returns the wait that this Error names, or else the wait named by the
// errors it wraps.  It returns zero when none of them names a wait.
func (err Error) GetRetryAfter() time.Duration {

	if err.RetryAfter > 0 {
		return err.RetryAfter
	}

	// RULE: An Error with no wait of its own MUST delegate.  RetryAfter's errors.As matches
	// this Error first, so continuing one level down is what searches the rest of the chain.
	return namedRetryAfter(err.WrappedValue)
}

// GetURL returns the help URL embedded in this Error.
func (err Error) GetURL() string {
	return err.URL
}

// GetDetails returns the error Details embedded in this Error.
func (err Error) GetDetails() []any {
	return err.Details
}

// GetTimestamp returns the error Timestamp embedded in this Error.
func (err Error) GetTimestamp() int64 {
	return err.Timestamp
}

// Unwrap supports Go 1.13+ error unwrapping
func (err Error) Unwrap() error {
	return err.WrappedValue
}
