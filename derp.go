// Package derp provides a standardized way to create and manage errors in Go applications.
package derp

import (
	"errors"
	"time"
)

/******************************************
 * New Derp
 ******************************************/

// BadRequest returns a (400) Bad Request error
// which indicates that the request is not properly formatted.
// https://www.rfc-editor.org/rfc/rfc9110.html#name-400-bad-request
func BadRequest(location string, message string, details ...any) Error {
	return newError(codeBadRequestError, location, message, details...)
}

// Unauthorized returns a (401) Unauthorized error
// which indicates that the request requires user authentication.
// https://www.rfc-editor.org/rfc/rfc9110.html#name-401-unauthorized
func Unauthorized(location string, message string, details ...any) Error {
	return newError(codeUnauthorizedError, location, message, details...)
}

// Forbidden returns a (403) Forbidden error
// which indicates that the current user does not have permissions to access the requested resource.
// https://www.rfc-editor.org/rfc/rfc9110.html#name-403-forbidden
func Forbidden(location string, message string, details ...any) Error {
	return newError(codeForbiddenError, location, message, details...)
}

// NotFound returns a (404) Not Found error
// which indicates that the requested resource does not exist,
// such as when database query returns "not found"
// https://www.rfc-editor.org/rfc/rfc9110.html#name-404-not-found
func NotFound(location string, message string, details ...any) Error {
	return newError(codeNotFoundError, location, message, details...)
}

// Gone returns a (410) Gone error
// which indicates that the resource requested is no longer available and will not be available again.
// https://www.rfc-editor.org/rfc/rfc9110.html#name-410-gone
func Gone(location string, message string, details ...any) Error {
	return newError(codeGoneError, location, message, details...)
}

// Teapot returns a (418) I'm a Teapot error
// which indicates that the server is a teapot that cannot serve HTTP requests.
// https://www.rfc-editor.org/rfc/rfc7168.html#name-418-im-a-teapot
// https://en.wikipedia.org/wiki/List_of_HTTP_status_codes#418
func Teapot(location string, message string, details ...any) Error {
	return newError(codeTeapotError, location, message, details...)
}

// MisdirectedRequest returns a (421) Misdirected Request error.
// which indicates that the request was made to the wrong server; that server is not able to produce a response.
// https://www.rfc-editor.org/rfc/rfc9110.html#name-421-misdirected-request
func MisdirectedRequest(location string, message string, details ...any) Error {
	return newError(codeMisdirectedRequestError, location, message, details...)
}

// Conflict returns a (409) Conflict error
// which indicates that the request conflicts with the current state of the target resource,
// such as a write that violates a unique constraint.
// https://www.rfc-editor.org/rfc/rfc9110.html#name-409-conflict
func Conflict(location string, message string, details ...any) Error {
	return newError(codeConflictError, location, message, details...)
}

// Validation returns a (422) Validation error
// which indicates that the request contains invalid data.
// https://www.rfc-editor.org/rfc/rfc9110.html#name-422-unprocessable-content
func Validation(message string, details ...any) Error {
	return newError(codeValidationError, "", message, details...)
}

// TooManyRequests returns a (429) Too Many Requests error
// which indicates that the caller must wait before trying again.  Name the wait with WithRetryAfter.
// https://www.rfc-editor.org/rfc/rfc6585.html#section-4
func TooManyRequests(location string, message string, details ...any) Error {
	return newError(codeTooManyRequestsError, location, message, details...)
}

// Internal returns a (500) Internal Server Error
// which represents a generic error message, given when an unexpected condition was encountered and no more specific message is suitable.
// https://www.rfc-editor.org/rfc/rfc9110.html#name-500-internal-server-error
func Internal(location string, message string, details ...any) Error {
	return newError(codeInternalError, location, message, details...)
}

// NotImplemented returns a (501) Not Implemented error
// which indicates that the server does not support the functionality required to fulfill the request.
// https://www.rfc-editor.org/rfc/rfc9110.html#name-501-not-implemented
func NotImplemented(location string, message string, details ...any) Error {
	return newError(codeNotImplementedError, location, message, details...)
}

// BadGateway returns a (502) Bad Gateway error
// which indicates that an upstream server returned an invalid response.
// https://www.rfc-editor.org/rfc/rfc9110.html#name-502-bad-gateway
func BadGateway(location string, message string, details ...any) Error {
	return newError(codeBadGatewayError, location, message, details...)
}

// Timeout returns a (524) Timeout error
// which indicates that the request took longer than an internal timeout threshold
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

// ErrorCode returns an error code for any error.  It reads the code from the outermost value
// in the chain that matches the ErrorCodeGetter interface, and assigns a generic "Internal
// Server Error" code 500 when no value in the chain carries one.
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

// Details retrieves the best-fit error details for any type of error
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
