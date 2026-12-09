package derp

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestOption(t *testing.T) {

	var f any = WithNotFound()

	_, ok := f.(Option)
	require.True(t, ok, "f should be an Option")
}

func TestOption_New(t *testing.T) {
	e := newError(codeNotFoundError, "Location", "Message", WithCode(codeInternalError))
	assert.Equal(t, codeInternalError, ErrorCode(e))
}

func TestOption_Wrap(t *testing.T) {

	e := errors.New("wrapped error")
	wrapped := Wrap(e, "Location", "Message", WithCode(codeInternalError))
	assert.Equal(t, codeInternalError, ErrorCode(wrapped))
}

func TestOption_WithBadGateway(t *testing.T) {
	e := newError(codeNotFoundError, "Location", "Message", WithBadGateway())
	assert.Equal(t, codeBadGatewayError, e.Code)
}

func TestOption_WithBadRequest(t *testing.T) {
	e := newError(codeNotFoundError, "Location", "Message", WithBadRequest())
	assert.Equal(t, codeBadRequestError, e.Code)
}

func TestOption_WithForbidden(t *testing.T) {
	e := newError(codeNotFoundError, "Location", "Message", WithForbidden())
	assert.Equal(t, codeForbiddenError, e.Code)
}

func TestOption_WithConflict(t *testing.T) {
	e := newError(codeNotFoundError, "Location", "Message", WithConflict())
	assert.Equal(t, codeConflictError, e.Code)
}

func TestOption_WithInternalError(t *testing.T) {
	e := newError(codeNotFoundError, "Location", "Message", WithInternal())
	assert.Equal(t, codeInternalError, e.Code)
}

func TestOption_WithNotFound(t *testing.T) {
	e := newError(codeNotFoundError, "Location", "Message", WithNotFound())
	assert.Equal(t, codeNotFoundError, e.Code)
}

func TestOption_WithUnauthorized(t *testing.T) {
	e := newError(codeNotFoundError, "Location", "Message", WithUnauthorized())
	assert.Equal(t, codeUnauthorizedError, e.Code)
}

func TestOption_WithLocation(t *testing.T) {
	e := newError(codeNotFoundError, "Location", "Message", WithLocation("New Location"))
	assert.Equal(t, "New Location", e.Location)
}

func TestOption_WithMessage(t *testing.T) {
	e := newError(codeNotFoundError, "Location", "Message", WithMessage("New Message"))
	assert.Equal(t, "New Message", e.Message)
}

func TestOption_WithWrappedValue(t *testing.T) {
	e := newError(codeNotFoundError, "Location", "Message", WithWrappedValue(errors.New("wrapped error")))
	assert.Equal(t, "wrapped error", e.WrappedValue.Error())
}

func TestWithCode(t *testing.T) {
	err := newError(123, "whatever", "dude", WithCode(404))
	assert.Equal(t, 404, ErrorCode(err))
}

func TestWithMessage(t *testing.T) {
	err := newError(123, "whatever", "dude", WithMessage("message"))
	assert.Equal(t, "message", Message(err))
}

func TestOption_Nil_New(t *testing.T) {

	var option Option

	e := newError(codeNotFoundError, "Location", "Message", option)
	assert.Equal(t, codeNotFoundError, e.Code)
	assert.Empty(t, e.Details)
}

func TestOption_Nil_Constructor(t *testing.T) {

	var option Option

	e := NotFound("Location", "Message", option)
	assert.Equal(t, codeNotFoundError, e.Code)
	assert.Empty(t, e.Details)
}

func TestOption_Nil_Wrap(t *testing.T) {

	var option Option

	wrapped := Wrap(NotFound("Inner", "Message"), "Location", "Message", option)

	var e Error
	require.True(t, errors.As(wrapped, &e))
	assert.Equal(t, codeNotFoundError, e.Code)
	assert.Empty(t, e.Details)
}

func TestOption_Nil_WrapIF(t *testing.T) {

	var option Option

	wrapped := WrapIf(NotFound("Inner", "Message"), "Location", "Message", option)
	require.Error(t, wrapped)

	var e Error
	require.True(t, errors.As(wrapped, &e))
	assert.Equal(t, codeNotFoundError, e.Code)
	assert.Empty(t, e.Details)
}

func TestOption_Nil_BetweenDetails(t *testing.T) {

	var option Option

	e := newError(codeNotFoundError, "Location", "Message", "first", option, "second")
	assert.Equal(t, []any{"first", "second"}, e.Details)
}

func TestOption_Nil_BesideRealOption(t *testing.T) {

	var option Option

	e := newError(codeNotFoundError, "Location", "Message", option, WithCode(codeInternalError), "detail")
	assert.Equal(t, codeInternalError, e.Code)
	assert.Equal(t, []any{"detail"}, e.Details)
}

func TestWithValidation(t *testing.T) {
	err := newError(codeBadRequestError, "location", "message", WithValidation())
	assert.Equal(t, codeValidationError, ErrorCode(err))
	assert.True(t, IsValidation(err))
	assert.Empty(t, err.Details)
}

func TestWithURL(t *testing.T) {
	err := NotFound("location", "message", WithURL("https://example.com/help"))
	assert.Equal(t, "https://example.com/help", err.URL)
	assert.Equal(t, "https://example.com/help", URL(err))
	assert.Empty(t, err.Details)
}

func TestOption_Uncalled(t *testing.T) {

	// An option written without its parentheses is applied, and is not stored as a detail.
	err := Internal("location", "message", WithNotFound, "detail")
	assert.Equal(t, codeNotFoundError, ErrorCode(err))
	assert.Equal(t, []any{"detail"}, err.Details)
}

func TestOption_Uncalled_Nil(t *testing.T) {

	var uncalled func() Option

	err := Internal("location", "message", uncalled, "detail")
	assert.Equal(t, codeInternalError, ErrorCode(err))
	assert.Equal(t, []any{"detail"}, err.Details)
}

func TestOption_Uncalled_ReturnsNil(t *testing.T) {

	uncalled := func() Option { return nil }

	err := Internal("location", "message", uncalled)
	assert.Equal(t, codeInternalError, ErrorCode(err))
	assert.Empty(t, err.Details)
}

func TestOption_Uncalled_WithArgument(t *testing.T) {

	// An option that needs an argument cannot be applied, so it is stored as a detail.
	err := Internal("location", "message", WithCode)
	assert.Equal(t, codeInternalError, ErrorCode(err))
	assert.Len(t, err.Details, 1)
}
