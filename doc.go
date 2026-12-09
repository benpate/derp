// Package derp builds errors that say what failed, where, and how to answer for it.
//
// Every error has an HTTP status code, the location that raised it, a message, and any number of
// details. A wrapped error keeps the whole chain beneath it, so a report shows each level.
//
// # Creating errors
//
// A constructor is named for its status code, and takes a location, a message, and details:
//
//	const location = "service.Stream.Load"
//	return derp.NotFound(location, "Stream does not exist", streamID)
//
// The constructors are [BadRequest], [Unauthorized], [Forbidden], [NotFound], [Conflict], [Gone],
// [Teapot], [MisdirectedRequest], [Validation], [TooManyRequests], [Internal], [NotImplemented],
// [BadGateway], and [Timeout]. [NewHTTPError] and [WrapHTTPError] record a failed HTTP
// transaction, with its credentials redacted.
//
// # Wrapping errors
//
// [Wrap] adds a location and a message to an error from any package, and keeps its status code.
// [WrapIf] does the same, and returns nil for a nil error, so it can end a function:
//
//	return derp.WrapIf(err, location, "Unable to save Stream", streamID)
//
// Both return the error interface, where the constructors return [Error]. WrapIf must be able to
// return nil, which a struct value cannot be.
//
// # Reading errors
//
// The readers accept any error, including nil and errors from other packages: [ErrorCode],
// [Message], [Location], [URL], [Details], [Timestamp], and [RetryAfter]. [RootMessage] and
// [RootLocation] read the error at the bottom of the chain. The predicates test the status code:
// [IsNotFound], [IsClientError], [IsServerError], and one for each constructor.
// [IsTooManyRequests] also returns how long to wait.
//
// # Options
//
// An [Option] among the details is applied to the error instead of being stored:
//
//	return derp.Wrap(err, location, "Remote server refused the request", derp.WithBadGateway())
//
// # Reporting errors
//
// Code that has a caller returns its error. Code that has none, such as a goroutine or a deferred
// cleanup, calls [Report], which sends the error to every [Reporter] set with [SetReporters].
//
// # What may change
//
// Error codes are HTTP status codes, and the JSON field names of an [Error] are stable. The text
// that [Error.Error] returns is for people to read, and its format may change.
//
// The derp-lint command in cmd/derp-lint reports a location that names the wrong function, and an
// option written without its parentheses.
package derp
