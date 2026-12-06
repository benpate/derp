/******************************************
 * Error Codes
 *
 * Derp recommends, but does not require, using HTTP status
 * codes as error codes.  The values used by the derp
 * constructor functions are enumerated here.
 ******************************************/

package derp

import "time"

// defaultRetryAfter is how long to wait when a rate-limited response names no wait of its own
const defaultRetryAfter = time.Minute

// maxRetryAfter is the longest wait that is accepted from the headers of a response
const maxRetryAfter = 24 * time.Hour

// retryAfterEpochSeconds is ten years of seconds. A larger number in a header is read as a Unix time.
const retryAfterEpochSeconds = 10 * 365 * 24 * 60 * 60

const (

	// codeBadRequestError indicates that the request is not properly formatted.
	// https://www.rfc-editor.org/rfc/rfc9110.html#name-400-bad-request
	codeBadRequestError = 400

	// codeUnauthorizedError indicates that the request requires user authentication.
	// https://www.rfc-editor.org/rfc/rfc9110.html#name-401-unauthorized
	codeUnauthorizedError = 401

	// codeForbiddenError means that the current user does not have the required permissions to access the requested resource.
	// https://www.rfc-editor.org/rfc/rfc9110.html#name-403-forbidden
	codeForbiddenError = 403

	// codeGoneError indicates that the resource requested is no longer available and will not be available again.
	// https://www.rfc-editor.org/rfc/rfc9110.html#name-410-gone
	codeGoneError = 410

	// codeNotFoundError represents a request for a resource that does not exist, such as a database query that returns "not found"
	// https://www.rfc-editor.org/rfc/rfc9110.html#name-404-not-found
	codeNotFoundError = 404

	// codeTeapotError indicates that the server is a teapot and cannot serve HTTP requests.
	// https://www.rfc-editor.org/rfc/rfc7168.html#name-418-im-a-teapot
	// https://en.wikipedia.org/wiki/List_of_HTTP_status_codes#418
	codeTeapotError = 418

	// codeMisdirectedRequestError indicates that the request was directed to a server that is not able to produce a response.
	// https://www.rfc-editor.org/rfc/rfc9110.html#name-421-misdirected-request
	codeMisdirectedRequestError = 421

	// codeConflictError indicates that the request conflicts with the current state of the target resource,
	// such as a write that violates a unique constraint.
	// https://www.rfc-editor.org/rfc/rfc9110.html#name-409-conflict
	codeConflictError = 409

	// codeValidationError represents a request that contains invalid data.
	// https://www.rfc-editor.org/rfc/rfc9110.html#name-422-unprocessable-content
	codeValidationError = 422

	// codeRequestTimeoutError indicates that the server gave up waiting for the client to finish its request.
	// https://www.rfc-editor.org/rfc/rfc9110.html#name-408-request-timeout
	codeRequestTimeoutError = 408

	// codeTooManyRequestsError indicates that the user has sent too many requests in a given amount of time.
	// https://www.rfc-editor.org/rfc/rfc9110.html#name-429-too-many-requests
	codeTooManyRequestsError = 429

	// codeInternalError represents a generic error message, given when an unexpected condition was encountered and no more specific message is suitable.
	// https://www.rfc-editor.org/rfc/rfc9110.html#name-500-internal-server-error
	codeInternalError = 500

	// codeNotImplementedError indicates that the server does not support the functionality required to fulfill the request.
	// https://www.rfc-editor.org/rfc/rfc9110.html#name-501-not-implemented
	codeNotImplementedError = 501

	// codeBadGatewayError indicates that an upstream server returned an invalid response,
	// such as a malformed body or a Content-Type that contradicts what was requested.
	// https://www.rfc-editor.org/rfc/rfc9110.html#name-502-bad-gateway
	codeBadGatewayError = 502

	// codeGatewayTimeoutError indicates that an upstream server did not answer in time.
	// https://www.rfc-editor.org/rfc/rfc9110.html#name-504-gateway-timeout
	codeGatewayTimeoutError = 504

	// codeTimeout is an unofficial server error, used by derp to indicate an internal timeout.
	// https://http.dev/524
	codeTimeout = 524
)
