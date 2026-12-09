package derp_test

import (
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"time"

	"github.com/benpate/derp"
)

func ExampleNotFound() {

	// A derp error works anywhere that a standard error does, and says more about what happened.
	err := derp.NotFound("service.Stream.Load", "Stream does not exist", "stream-id", 12345)

	// A caller can read the code, the location, and the message.
	fmt.Println(derp.ErrorCode(err))
	fmt.Println(derp.Location(err))
	fmt.Println(derp.Message(err))
	// Output:
	// 404
	// service.Stream.Load
	// Stream does not exist
}

func ExampleWrap() {

	// Each level of a call adds its own location and message.
	inner := derp.NotFound("service.Stream.Load", "Stream does not exist")
	middle := derp.Wrap(inner, "service.Stream.LoadParent", "Unable to load parent", "stream-id")
	outer := derp.Wrap(middle, "handler.GetStream", "Unable to render page")

	// The code travels outward, and the root location and message stay reachable.
	fmt.Println(derp.ErrorCode(outer))
	fmt.Println(derp.RootLocation(outer))
	fmt.Println(derp.RootMessage(outer))
	// Output:
	// 404
	// service.Stream.Load
	// Stream does not exist
}

func ExampleWrap_standardErrors() {

	// Wrap accepts an error from a package that does not use derp.
	err := errors.New("something failed")

	// An option among the details sets the code.
	result := derp.Wrap(err, "service.Stream.Save", "Unable to save Stream", derp.WithNotFound(), "stream-id")

	// The standard error stays in the chain, where errors.Is finds it.
	fmt.Println(derp.ErrorCode(result))
	fmt.Println(errors.Is(result, err))
	// Output:
	// 404
	// true
}

func ExampleWrapIf() {

	save := func(fail bool) error {

		var err error

		if fail {
			err = errors.New("disk is full")
		}

		// WrapIf returns nil for a nil error, so it can end a function.
		return derp.WrapIf(err, "service.Stream.Save", "Unable to save Stream")
	}

	fmt.Println(save(false))
	fmt.Println(save(true))
	// Output:
	// <nil>
	// service.Stream.Save: Unable to save Stream
}

func ExampleIsNotFound() {

	err := derp.NotFound("service.Stream.Load", "Stream does not exist")
	wrapped := derp.Wrap(err, "handler.GetStream", "Unable to render page")

	// A predicate reads the code through any number of wrappers.
	fmt.Println(derp.IsNotFound(wrapped))
	fmt.Println(derp.IsClientError(wrapped))
	fmt.Println(derp.IsServerError(wrapped))
	// Output:
	// true
	// true
	// false
}

func ExampleIsTooManyRequests() {

	err := derp.TooManyRequests("service.Feed.Poll", "Remote server is rate limiting requests", derp.WithRetryAfter(30*time.Second))

	// The second result is how long to wait.  It is one minute when the error names no wait.
	if limited, wait := derp.IsTooManyRequests(err); limited {
		fmt.Println("try again in", wait)
	}
	// Output:
	// try again in 30s
}

// printReporter is a Reporter that prints the message of each error.
type printReporter struct{}

func (printReporter) Report(err error) {
	fmt.Println("reported:", derp.Message(err))
}

func ExampleReport() {

	// Reporters are set once, at startup.  This example restores the list when it ends.
	original := derp.Reporters()
	defer derp.SetReporters(original...)

	derp.SetReporters(printReporter{})

	// Code with no caller to return an error to reports it.
	derp.Report(derp.Internal("consumer.SendEmail", "Unable to send email"))
	// Output:
	// reported: Unable to send email
}

func ExampleNewHTTPError() {

	request := httptest.NewRequest(http.MethodGet, "https://example.com/feed", nil)

	recorder := httptest.NewRecorder()
	recorder.WriteHeader(http.StatusServiceUnavailable)
	response := recorder.Result()
	defer func() { _ = response.Body.Close() }()

	// An HTTPError records the request and the response, and takes its code from the response.
	err := derp.NewHTTPError(request, response)

	fmt.Println(derp.ErrorCode(err))
	fmt.Println(derp.IsServerError(err))
	// Output:
	// 503
	// true
}
