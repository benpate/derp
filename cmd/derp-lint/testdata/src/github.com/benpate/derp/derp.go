// Package derp is a stub of github.com/benpate/derp for the analyzer tests.
package derp

type Error struct{ Code int }

func (e Error) Error() string { return "" }

type Option func(*Error)

func Internal(location string, message string, details ...any) Error { return Error{} }

func WithNotFound() Option { return nil }

func WithCode(code int) Option { return nil }

func Message(err error) string { return "" }
