package derp

import (
	"errors"
	"time"
)

/******************************************
 * New Derp
 ******************************************/

// BadRequest returns a 400 (Bad Request) error: the request is not properly formatted.
// https://www.rfc-editor.org/rfc/rfc9110.html#name-400-bad-request
func BadRequest(location string, message string, details ...any) Error {
	return newError(codeBadRequestError, location, message, details...)
}

// Unauthorized returns a 401 (Unauthorized) error: the request requires user authentication.
// https://www.rfc-editor.org/rfc/rfc9110.html#name-401-unauthorized
func Unauthorized(location string, message string, details ...any) Error {
	return newError(codeUnauthorizedError, location, message, details...)
}

// Forbidden returns a 403 (Forbidden) error: the current user may not access the requested resource.
// https://www.rfc-editor.org/rfc/rfc9110.html#name-403-forbidden
func Forbidden(location string, message string, details ...any) Error {
	return newError(codeForbiddenError, location, message, details...)
}

// NotFound returns a 404 (Not Found) error: the requested resource does not exist.
// https://www.rfc-editor.org/rfc/rfc9110.html#name-404-not-found
func NotFound(location string, message string, details ...any) Error {
	return newError(codeNotFoundError, location, message, details...)
}

// Gone returns a 410 (Gone) error: the resource is no longer available and will not be available again.
// https://www.rfc-editor.org/rfc/rfc9110.html#name-410-gone
func Gone(location string, message string, details ...any) Error {
	return newError(codeGoneError, location, message, details...)
}

// Teapot returns a 418 (I'm a Teapot) error: the server is a teapot that cannot serve HTTP requests.
// https://www.rfc-editor.org/rfc/rfc7168.html#name-418-im-a-teapot
func Teapot(location string, message string, details ...any) Error {
	return newError(codeTeapotError, location, message, details...)
}

// MisdirectedRequest returns a 421 (Misdirected Request) error: the request reached a server that cannot answer it.
// https://www.rfc-editor.org/rfc/rfc9110.html#name-421-misdirected-request
func MisdirectedRequest(location string, message string, details ...any) Error {
	return newError(codeMisdirectedRequestError, location, message, details...)
}

// Conflict returns a 409 (Conflict) error: the request conflicts with the resource, such as a write that violates a unique constraint.
// https://www.rfc-editor.org/rfc/rfc9110.html#name-409-conflict
func Conflict(location string, message string, details ...any) Error {
	return newError(codeConflictError, location, message, details...)
}

// Validation returns a 422 (Validation) error: the request contains invalid data.  It takes no location.
// https://www.rfc-editor.org/rfc/rfc9110.html#name-422-unprocessable-content
func Validation(message string, details ...any) Error {
	return newError(codeValidationError, "", message, details...)
}

// TooManyRequests returns a 429 (Too Many Requests) error: the caller must wait before trying again.  Name the wait with WithRetryAfter.
// https://www.rfc-editor.org/rfc/rfc6585.html#section-4
func TooManyRequests(location string, message string, details ...any) Error {
	return newError(codeTooManyRequestsError, location, message, details...)
}

// Internal returns a 500 (Internal Server Error): an unexpected condition that no more specific code describes.
// https://www.rfc-editor.org/rfc/rfc9110.html#name-500-internal-server-error
func Internal(location string, message string, details ...any) Error {
	return newError(codeInternalError, location, message, details...)
}

// NotImplemented returns a 501 (Not Implemented) error: the server does not support what the request needs.
// https://www.rfc-editor.org/rfc/rfc9110.html#name-501-not-implemented
func NotImplemented(location string, message string, details ...any) Error {
	return newError(codeNotImplementedError, location, message, details...)
}

// BadGateway returns a 502 (Bad Gateway) error: an upstream server returned an invalid response.
// https://www.rfc-editor.org/rfc/rfc9110.html#name-502-bad-gateway
func BadGateway(location string, message string, details ...any) Error {
	return newError(codeBadGatewayError, location, message, details...)
}

// Timeout returns a 524 (Timeout) error: the request took longer than an internal timeout threshold.
// https://http.dev/524
func Timeout(location string, message string, details ...any) Error {
	return newError(codeTimeout, location, message, details...)
}

// newError returns a new Error object
func newError(code int, location string, message string, details ...any) Error {

	result := Error{
		Location:  location,
		Code:      code,
		Message:   message,
		Details:   make([]any, 0, len(details)),
		Timestamp: time.Now().Unix(),
	}

	result.applyDetails(details)

	return result
}

/******************************************
 * Data Accessor Functions
 ******************************************/

// Message retrieves the best-fit error message for any type of error
func Message(err error) string {

	// double nil check to make nilaway happy
	if IsNil(err) || err == nil {
		return ""
	}

	if getter, ok := err.(MessageGetter); ok {
		return getter.GetMessage()
	}

	return err.Error()
}

// ErrorCode returns the HTTP status code of any error: the code of the outermost error in the chain
// that has one, 500 when none does, and zero for a nil error.
func ErrorCode(err error) int {

	// double nil check to make nilaway happy
	if IsNil(err) || err == nil {
		return 0
	}

	if getter, ok := err.(ErrorCodeGetter); ok {
		return getter.GetErrorCode()
	}

	// RULE: A foreign error that WRAPS a derp error still describes a derp condition, so the code
	// must survive the foreign layer.  html/template is the case that forced this: it reports a
	// failing method as its own ExecError, which turned every 401 underneath it into a 500.
	var getter ErrorCodeGetter

	if errors.As(err, &getter) {
		return getter.GetErrorCode()
	}

	return codeInternalError
}

// Location retrieves the best-fit error location for any type of error
func Location(err error) string {

	// double nil check to make nilaway happy
	if IsNil(err) || err == nil {
		return ""
	}

	if getter, ok := err.(LocationGetter); ok {
		return getter.GetLocation()
	}

	return ""
}

// RetryAfter returns how long to wait before trying again: the wait that the error chain names,
// or one minute when it names none.  It returns zero only for a nil error.
func RetryAfter(err error) time.Duration {

	// double nil check to make nilaway happy
	if IsNil(err) || err == nil {
		return 0
	}

	if wait := namedRetryAfter(err); wait > 0 {
		return wait
	}

	// RULE: This is the one place the default is applied.  A wait of zero gets it too,
	// so that a host that always answers "retry now" cannot make its caller spin.
	return defaultRetryAfter
}

// namedRetryAfter returns the wait that the error chain names, or zero when it names none.
func namedRetryAfter(err error) time.Duration {

	// double nil check to make nilaway happy
	if IsNil(err) || err == nil {
		return 0
	}

	// RULE: A foreign error that WRAPS a derp error still describes a derp condition, so the
	// duration must survive the foreign layer -- the same rule ErrorCode follows, and for the
	// same reason.  Error.GetRetryAfter continues the search from whatever this matches.
	var getter RetryAfterGetter

	if errors.As(err, &getter) {
		return getter.GetRetryAfter()
	}

	return 0
}

// URL returns the first help URL found in the error chain, searching joined errors as well.
// It returns an empty string when no error in the chain has one.
func URL(err error) string {

	// double nil check to make nilaway happy
	if IsNil(err) || err == nil {
		return ""
	}

	// The outermost URL wins, so a wrapper can replace the help page of the error beneath it.
	if getter, ok := err.(URLGetter); ok {
		if url := getter.GetURL(); url != "" {
			return url
		}
	}

	// An error made by errors.Join has several inner errors, which errors.Unwrap does not return.
	if joined, ok := err.(interface{ Unwrap() []error }); ok {
		for _, inner := range joined.Unwrap() {
			if url := URL(inner); url != "" {
				return url
			}
		}

		return ""
	}

	return URL(errors.Unwrap(err))
}

// Timestamp returns the Unix time (in seconds) when the outermost error was created,
// or zero when that error does not record one.
func Timestamp(err error) int64 {

	// double nil check to make nilaway happy
	if IsNil(err) || err == nil {
		return 0
	}

	if getter, ok := err.(TimestampGetter); ok {
		return getter.GetTimestamp()
	}

	return 0
}

// Details returns the details of any error, or nil when it has none.
// The result is the error's own slice, so the caller must not modify it.
func Details(err error) []any {

	// double nil check to make nilaway happy
	if IsNil(err) || err == nil {
		return nil
	}

	if getter, ok := err.(DetailsGetter); ok {
		return getter.GetDetails()
	}

	return nil
}

// Serialize converts any error into its JSON string representation.  An error with no JSON
// form of its own is written as its message, so only a nil error returns an empty string.
func Serialize(err error) string {

	// double nil check to make nilaway happy
	if IsNil(err) || err == nil {
		return ""
	}

	return string(encodeError(err))
}

/******************************************
 * Root Values find the deepest properties available
 ******************************************/

// RootMessage returns the deepest message
// available within a chain of wrapped errors.
func RootMessage(err error) string {

	// double nil check to make nilaway happy
	if IsNil(err) || err == nil {
		return ""
	}

	// Prefer the deepest non-empty message found further down the chain.
	if rootMessage := RootMessage(errors.Unwrap(err)); rootMessage != "" {
		return rootMessage
	}

	return Message(err)
}

// RootLocation returns the deepest location
// defined within a chain of wrapped errors.
func RootLocation(err error) string {

	// double nil check to make nilaway happy
	if IsNil(err) || err == nil {
		return ""
	}

	// Prefer the deepest non-empty location found further down the chain.
	if rootLocation := RootLocation(errors.Unwrap(err)); rootLocation != "" {
		return rootLocation
	}

	return Location(err)
}
