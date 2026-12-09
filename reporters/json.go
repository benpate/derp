package reporters

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
)

// JSON prints errors to the standard error stream as indented JSON.
type JSON struct{}

// Report implements the `derp.Reporter` interface, which allows the JSON
// reporter to be called by the derp.Report() method.
func (JSON) Report(err error) {

	if err == nil {
		return
	}

	// A failure to write to stderr has nowhere else to be reported
	_, _ = fmt.Fprintln(os.Stderr, string(encode(err)))
}

// encode returns indented JSON for any error.  An error that encodes to nothing,
// or that cannot be encoded, is written as its message so that the report is not empty.
func encode(err error) []byte {

	if result, ok := safeMarshalIndent(err); ok && hasContent(result) {
		return result
	}

	// A struct with one string field always encodes, so this call cannot fail
	result, _ := safeMarshalIndent(struct {
		Message string `json:"message"`
	}{Message: safeErrorText(err)})

	return result
}

// safeMarshalIndent encodes a value as indented JSON, and returns FALSE if the value
// cannot be encoded or if its own MarshalJSON method panics.
func safeMarshalIndent(value any) (result []byte, ok bool) {

	defer func() {
		if recover() != nil {
			result, ok = nil, false
		}
	}()

	encoded, err := json.MarshalIndent(value, "", "\t")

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
