package derp

import "time"

// Wrap returns a new error that wraps the inner one, and is never nil, even for a nil inner error.
// It returns `error`, not `Error`, so that it and WrapIf can stand in for one another.
func Wrap(inner error, location string, message string, details ...any) error {

	// double nil check to make nilaway happy.  NotNil also catches typed-nil
	// pointers, which would panic when Error() is called on them below.
	if (inner != nil) && NotNil(inner) {

		// If the inner error is not a derp.Error, then serialize it into the details.
		// derp.Errors are skipped because WrappedValue already preserves everything they carry.
		switch inner.(type) {
		case Error, *Error:
		default:
			// Clipped before appending: when the caller passes its own slice with `...`,
			// `details` aliases that slice, and a bare append would write into the
			// caller's spare capacity.
			details = append(details[:len(details):len(details)], inner.Error())
		}
	}

	result := Error{
		WrappedValue: inner,
		Location:     location,
		Message:      message,
		Details:      make([]any, 0, len(details)),
		Timestamp:    time.Now().Unix(),
		Code:         ErrorCode(inner),
	}

	result.applyDetails(details)

	return result
}

// WrapIf returns Wrap's result for a non-nil inner error, and nil for a nil one.
// It returns `error`, not `Error`, because a struct value cannot be nil.
func WrapIf(inner error, location string, message string, details ...any) error {

	// If the inner error is nil, then the wrapped error is nil, too.
	if IsNil(inner) {
		return nil
	}

	return Wrap(inner, location, message, details...)
}
