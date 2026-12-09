package derp

import "time"

// Option modifies a derp.Error.  Pass one among the details of a constructor or of Wrap, and it is
// applied instead of being stored as a detail.  A nil Option is skipped.
type Option func(*Error)

// applyDetails calls each Option in the list, and appends every other value to Details.
func (err *Error) applyDetails(details []any) {

	for _, detail := range details {

		switch typed := detail.(type) {

		case Option:
			err.applyOption(typed)

		// An option written without its parentheses, such as `derp.WithNotFound`, is applied too.
		case func() Option:
			if typed != nil {
				err.applyOption(typed())
			}

		default:
			err.Details = append(err.Details, detail)
		}
	}
}

// applyOption calls one Option. A nil Option is skipped, because calling it would panic.
func (err *Error) applyOption(option Option) {

	if option == nil {
		return
	}

	option(err)
}

// WithCode returns an option that sets the derp.Error code
func WithCode(code int) Option {
	return func(e *Error) {
		e.Code = code
	}
}

// WithBadGateway returns an option that sets the derp.Error code to 502 (Bad Gateway)
func WithBadGateway() Option {
	return WithCode(codeBadGatewayError)
}

// WithBadRequest returns an option that sets the derp.Error code to 400 (Bad Request)
func WithBadRequest() Option {
	return WithCode(codeBadRequestError)
}

// WithForbidden returns an option that sets the derp.Error code to 403 (Forbidden)
func WithForbidden() Option {
	return WithCode(codeForbiddenError)
}

// WithConflict returns an option that sets the derp.Error code to 409 (Conflict)
func WithConflict() Option {
	return WithCode(codeConflictError)
}

// WithNotFound returns an option that sets the derp.Error code to 404 (Not Found)
func WithNotFound() Option {
	return WithCode(codeNotFoundError)
}

// WithInternal returns an option that sets the derp.Error code to 500 (Internal Server Error)
func WithInternal() Option {
	return WithCode(codeInternalError)
}

// WithTooManyRequests returns an option that sets the derp.Error code to 429 (Too Many Requests)
func WithTooManyRequests() Option {
	return WithCode(codeTooManyRequestsError)
}

// WithUnauthorized returns an option that sets the derp.Error code to 401 (Unauthorized)
func WithUnauthorized() Option {
	return WithCode(codeUnauthorizedError)
}

// WithValidation returns an option that sets the derp.Error code to 422 (Validation)
func WithValidation() Option {
	return WithCode(codeValidationError)
}

// WithWrappedValue returns an option that sets the derp.Error wrapped value
func WithWrappedValue(inner error) Option {
	return func(e *Error) {
		e.WrappedValue = inner
	}
}

// WithMessage returns an option that sets the derp.Error message
func WithMessage(message string) Option {
	return func(e *Error) {
		e.Message = message
	}
}

// WithRetryAfter returns an option that sets how long to wait before trying again.
// A wait of zero or less names no wait, so RetryAfter gives its default.
func WithRetryAfter(wait time.Duration) Option {
	return func(e *Error) {
		e.RetryAfter = wait
	}
}

// WithURL returns an option that sets the derp.Error help URL: a web page with more information about the error
func WithURL(url string) Option {
	return func(e *Error) {
		e.URL = url
	}
}

// WithLocation returns an option that sets the derp.Error location
func WithLocation(location string) Option {
	return func(e *Error) {
		e.Location = location
	}
}
