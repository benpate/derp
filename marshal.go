package derp

import (
	"bytes"
	"encoding/json"
	"fmt"
)

// messageJSON is the JSON form of an error that has no JSON form of its own.
type messageJSON struct {
	Message string `json:"message"`
}

// encodedError is an error that has already been encoded as JSON.
type encodedError json.RawMessage

// Error implements the error interface.
func (err encodedError) Error() string {
	return string(err)
}

// MarshalJSON implements json.Marshaler by returning the JSON as it is.
func (err encodedError) MarshalJSON() ([]byte, error) {
	return err, nil
}

// MarshalJSON implements json.Marshaler.  The field names are stable, because stored reports are read later.
// A detail that cannot be encoded is written as its type name, and a wrapped error with no JSON form as its message.
func (err Error) MarshalJSON() ([]byte, error) {

	// A type with no methods encodes from the struct tags, and does not call this method again
	type plain Error

	err.Details = encodeDetails(err.Details)
	err.WrappedValue = encodeWrapped(err.WrappedValue)

	return json.Marshal(plain(err))
}

// MarshalJSON implements json.Marshaler.  A wrapped error with no JSON form is written as its message.
func (err HTTPError) MarshalJSON() ([]byte, error) {

	// A type with no methods encodes from the struct tags, and does not call this method again
	type plain HTTPError

	err.WrappedValue = encodeWrapped(err.WrappedValue)

	return json.Marshal(plain(err))
}

// encodeWrapped returns a wrapped error in a form that always encodes, or nil for a nil error.
func encodeWrapped(err error) error {

	if err == nil {
		return nil
	}

	return encodedError(encodeError(err))
}

// encodeError returns the JSON for any error, or nil for a nil error.
// An error that encodes to nothing is written as its message, so that its text is kept.
func encodeError(err error) json.RawMessage {

	if err == nil {
		return nil
	}

	if result, ok := safeMarshal(err); ok && hasContent(result) {
		return result
	}

	// messageJSON contains one string, so this call cannot fail
	result, _ := safeMarshal(messageJSON{Message: safeErrorText(err)})
	return result
}

// encodeDetails returns each detail in a form that always encodes.  A detail that cannot be
// encoded is replaced by its type name, so that one bad value does not erase the others.
func encodeDetails(details []any) []any {

	result := make([]any, len(details))

	for index, detail := range details {

		if encoded, ok := safeMarshal(detail); ok {
			result[index] = encoded
			continue
		}

		result[index] = fmt.Sprintf("%T", detail)
	}

	return result
}

// safeMarshal encodes a value as JSON, and returns FALSE if the value cannot be encoded
// or if its own MarshalJSON method panics.
func safeMarshal(value any) (result json.RawMessage, ok bool) {

	defer func() {
		if recover() != nil {
			result, ok = nil, false
		}
	}()

	encoded, err := json.Marshal(value)

	if err != nil {
		return nil, false
	}

	return encoded, true
}

// safeErrorText returns the text of an error, or its type name if its Error method panics.
func safeErrorText(err error) (result string) {

	defer func() {
		if recover() != nil {
			result = fmt.Sprintf("%T", err)
		}
	}()

	return err.Error()
}

// hasContent returns TRUE if the JSON is something other than an empty object or null.
func hasContent(value []byte) bool {

	if bytes.Equal(value, []byte("{}")) {
		return false
	}

	if bytes.Equal(value, []byte("null")) {
		return false
	}

	return true
}
