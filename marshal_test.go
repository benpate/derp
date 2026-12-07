package derp

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"
)

// plainError and plainHTTPError have no methods, so they encode with the struct tags alone.
type plainError Error
type plainHTTPError HTTPError

// panickingDetail is a value whose MarshalJSON method panics.
type panickingDetail struct{}

func (panickingDetail) MarshalJSON() ([]byte, error) { panic("no JSON") }

// panickingError is an error whose Error method panics.
type panickingError struct{}

func (panickingError) Error() string { panic("no text") }

// TestError_MarshalJSON_Unchanged verifies that an error which encoded before
// MarshalJSON was added still encodes to the same bytes.
func TestError_MarshalJSON_Unchanged(t *testing.T) {

	inner := NotFound("inner", "Inner <message> & more", "detail")

	tests := []Error{
		{},
		BadRequest("location", "message"),
		Internal("location", "message", "text", 42, 1.5, true, nil, []string{"a", "b"}, map[string]any{"key": "<value>"}),
		{Code: 500, Location: "location", Message: "message", URL: "https://example.com/?a=1&b=2", Details: []any{}, TimeStamp: 12345},
		{Code: 404, Location: "outer", Message: "message", TimeStamp: 12345, WrappedValue: inner},
		{Code: 404, Location: "outer", Message: "message", TimeStamp: 12345, WrappedValue: &inner},
	}

	for index, test := range tests {
		t.Run(fmt.Sprint(index), func(t *testing.T) {

			expected, err := json.Marshal(plainError(test))
			require.NoError(t, err)

			actual, err := json.Marshal(test)
			require.NoError(t, err)

			require.Equal(t, string(expected), string(actual))
		})
	}
}

// TestHTTPError_MarshalJSON_Unchanged verifies that an HTTPError which encoded before
// MarshalJSON was added still encodes to the same bytes.
func TestHTTPError_MarshalJSON_Unchanged(t *testing.T) {

	tests := []HTTPError{
		{},
		{
			Request:  HTTPRequestReport{URL: "https://example.com/?a=1&b=2", Method: "GET", Header: http.Header{"Accept": []string{"text/html"}}},
			Response: HTTPResponseReport{StatusCode: 429, Status: "429 Too Many Requests", Header: http.Header{"Retry-After": []string{"120"}}, Body: "<html>", BodyTruncated: true},
			Message:  "message",
		},
		{
			Response:     HTTPResponseReport{StatusCode: 500},
			WrappedValue: Internal("inner", "message", "detail"),
		},
	}

	for index, test := range tests {
		t.Run(fmt.Sprint(index), func(t *testing.T) {

			expected, err := json.Marshal(plainHTTPError(test))
			require.NoError(t, err)

			actual, err := json.Marshal(test)
			require.NoError(t, err)

			require.Equal(t, string(expected), string(actual))
		})
	}
}

// TestError_MarshalJSON_UnencodableDetail verifies that a detail which cannot be
// encoded is written as its type name, and the rest of the report is kept.
func TestError_MarshalJSON_UnencodableDetail(t *testing.T) {

	err := Error{
		Code:     500,
		Location: "location",
		Message:  "message",
		Details:  []any{"first", make(chan int), func() {}, panickingDetail{}, map[string]any{"x": func() {}}, "last"},
	}

	expected := `{"code":500,"location":"location","message":"message","details":["first","chan int","func()","derp.panickingDetail","map[string]interface {}","last"],"timestamp":0}`

	require.Equal(t, expected, Serialize(err))

	actual, marshalError := json.Marshal(err)
	require.NoError(t, marshalError)
	require.Equal(t, expected, string(actual))
}

// TestError_MarshalJSON_WrappedText verifies that a wrapped error with no JSON form
// of its own is written as its message.
func TestError_MarshalJSON_WrappedText(t *testing.T) {

	err := Error{Code: 500, Location: "location", Message: "message", WrappedValue: errors.New("disk full")}
	require.Equal(t, `{"code":500,"location":"location","message":"message","timestamp":0,"innerError":{"message":"disk full"}}`, Serialize(err))

	httpError := HTTPError{WrappedValue: errors.New("disk full")}
	require.Contains(t, Serialize(httpError), `"innerError":{"message":"disk full"}`)

	// WithWrappedValue replaces the wrapped error, and its text is still reported
	replaced := Internal("location", "message", WithWrappedValue(errors.New("disk full")))
	require.Contains(t, Serialize(replaced), `"innerError":{"message":"disk full"}`)

	// A wrapped nil pointer encodes to null, so it is written as its type name
	var pointer *Error
	require.Contains(t, Serialize(Error{WrappedValue: pointer}), `"innerError":{"message":"*derp.Error"}`)

	// A wrapped error whose Error method panics is written as its type name
	panicked := Error{WrappedValue: panickingError{}}
	require.Contains(t, Serialize(panicked), `"innerError":{"message":"derp.panickingError"}`)
}

// TestSerialize_NeverEmpty verifies that only a nil error serializes to an empty string.
func TestSerialize_NeverEmpty(t *testing.T) {

	require.Equal(t, "", Serialize(nil))

	// A standard error encodes to an empty object, so its message is written
	require.Equal(t, `{"message":"disk full"}`, Serialize(errors.New("disk full")))

	// A foreign wrapper is written as its own message
	wrapped := fmt.Errorf("saving: %w", NotFound("location", "No user"))
	require.Equal(t, `{"message":"saving: location: No user"}`, Serialize(wrapped))

	// An error whose Error method panics is written as its type name
	require.Equal(t, `{"message":"derp.panickingError"}`, Serialize(panickingError{}))

	// A pointer to an Error encodes as the Error does
	inner := NotFound("location", "message")
	require.Equal(t, Serialize(inner), Serialize(&inner))
}

// TestEncodeError verifies the two helpers that MarshalJSON does not reach on its own.
func TestEncodeError(t *testing.T) {

	// A nil error has no JSON
	require.Nil(t, encodeError(nil))
	require.NoError(t, encodeWrapped(nil))

	// An encoded error reports its JSON as its text
	require.Equal(t, `{"message":"disk full"}`, encodeWrapped(errors.New("disk full")).Error())
}
