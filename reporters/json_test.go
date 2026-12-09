package reporters

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/require"
)

// encodable is an error with a JSON form of its own.
type encodable struct {
	Code int `json:"code"`
}

func (encodable) Error() string { return "encodable" }

// unencodable is an error whose JSON form cannot be produced.
type unencodable struct {
	Channel chan int `json:"channel"`
}

func (unencodable) Error() string { return "unencodable error" }

// panicking is an error whose MarshalJSON and Error methods both panic.
type panicking struct{}

func (panicking) Error() string                { panic("no text") }
func (panicking) MarshalJSON() ([]byte, error) { panic("no JSON") }

// nullJSON is an error whose JSON form is null.
type nullJSON struct{}

func (nullJSON) Error() string                { return "null error" }
func (nullJSON) MarshalJSON() ([]byte, error) { return []byte("null"), nil }

// TestJSON_Report verifies that JSON.Report prints an error without panicking.
// (This package cannot import derp without creating an import cycle.)
func TestJSON_Report(t *testing.T) {

	require.NotPanics(t, func() {
		JSON{}.Report(errors.New("something went wrong"))
		JSON{}.Report(nil)
		JSON{}.Report(panicking{})
	})
}

// TestEncode verifies that no error is reported as an empty object or an empty line.
func TestEncode(t *testing.T) {

	// An error with its own JSON form is printed in that form
	require.JSONEq(t, `{"code":404}`, string(encode(encodable{Code: 404})))

	// A standard error encodes to an empty object, so its message is printed
	require.JSONEq(t, `{"message":"disk full"}`, string(encode(errors.New("disk full"))))

	// An error that cannot be encoded is printed as its message
	require.JSONEq(t, `{"message":"unencodable error"}`, string(encode(unencodable{})))

	// An error that panics is printed as its type name
	require.JSONEq(t, `{"message":"reporters.panicking"}`, string(encode(panicking{})))

	// An error that encodes to null is printed as its message
	require.JSONEq(t, `{"message":"null error"}`, string(encode(nullJSON{})))
}
