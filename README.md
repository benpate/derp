# DERP 🤪

[![Go Reference](https://pkg.go.dev/badge/github.com/benpate/derp.svg)](https://pkg.go.dev/github.com/benpate/derp)
[![Version](https://img.shields.io/github/v/release/benpate/derp?include_prereleases&style=flat-square&color=brightgreen)](https://github.com/benpate/derp/releases)
[![Build Status](https://img.shields.io/github/actions/workflow/status/benpate/derp/go.yml?branch=main)](https://github.com/benpate/derp/actions/workflows/go.yml)
[![Go Report Card](https://goreportcard.com/badge/github.com/benpate/derp?style=flat-square)](https://goreportcard.com/report/github.com/benpate/derp)
[![Codecov](https://img.shields.io/codecov/c/github/benpate/derp.svg?style=flat-square)](https://codecov.io/gh/benpate/derp)

## Better Error Reporting for Go

Derp is a drop-in replacement for the default error objects, and can be used anywhere that expects or requires an error value. It enhances Go's default with additional tracking codes, error nesting, and plug-ins for reporting errors to external sources.

## 1. More Informative Errors

Derp encapsulates all of the data you can collect to troubleshoot the root cause of runtime errors. Here's a quick look at each argument.

* **Location** The location where the error took place, typically the name of the package and function
* **Message** A human readable description of the error
* **Code** A custom error code for tracking exactly what error occurred.
* **Error** Nested error that lets you see down the call stack
* **Details** Variadic of additional parameters that may be helpful in debugging this error.

```go

func InnerFunc(arg1 string) error {

    if err := doTheThing(); err != nil {
        // Derp creates errors with more troubleshooting info than standard errors.
        return derp.NotFound("App.InnerFunc", "Error doing the thing", err.Error(), arg1)
    }

    return nil
}

func OuterFunc(arg1 string, arg2 string) error {

    // Call InnerFunc with required arguments.
    if err := InnerFunction(arg1); err != nil {

        // Wraps errors with additional details and nested stack trace.
        return derp.Wrap(err, "App.OuterFunc", "Error calling InnerFunction", arg1, arg2)
    }

	return nil
}

```

## 2. Nested Errors

Derp lets you include information about your entire call stack, so that you can pinpoint exactly what's going on, and how you got there. You can embed any object that supports the `Error` interface.

### Error Codes

Every derp error is defined with a specific error code, corresponding to the standard [HTTP status codes](https://www.rfc-editor.org/rfc/rfc9110.html#name-status-codes). These are created with helper functions such as `Internal` and `NotFound`. To help you dig to the original cause of the error, nested error codes will "bubble up" from the original root cause, unless you specifically override them.

## 3. Reporters

The derp package uses reporters to deliver errors to an external source. A reporter can send the error to the error console, to a database, an external service, or anywhere else you desire.

Reporters are configured on a system-wide basis, usually when your application starts up. If you don't set up any reporters, then the default setting is to write each error to the standard error stream as JSON. A report is never empty: an error with no JSON form of its own is written as `{"message": ...}`, and a detail that cannot be encoded is written as its type name.

The reporter list is safe for concurrent use: readers are wait-free, and `derp.SetReporters` replaces the whole list in one atomic swap. So an application may also reconfigure its reporters at runtime (say, when a server reloads its logging configuration) while other goroutines are reporting errors. `derp.Reporters` returns a copy of the current list, which lets a test replace the reporters and then put back what was there:

```go
previous := derp.Reporters()
derp.SetReporters(recorder)
t.Cleanup(func() { derp.SetReporters(previous...) })
```

A reporter handles its own failures. If one panics, `derp.Report` recovers, discards the panic, and still calls the reporters after it. A nil reporter is left out of the list.

```go
// A reporter is any type that has a Report method.
type databaseReporter struct {
    collection *mongo.Collection
}

func (reporter databaseReporter) Report(err error) {
    // Insert the error into your database.
}

func init() {

    // Replace the default reporters.JSON{} with the database reporter.
    derp.SetReporters(databaseReporter{collection: collection})
}

func SomewhereInYourCode() {
    // Report passes the error to each of the configured
    // reporters, to deliver the error to its destination.
    derp.Report(derp.Internal("location", "description", 0, nil))
}
```

## 4. Error Classification

Derp uses HTTP status codes to classify error states, and includes several functions to determine "categories" of errors:

```go
derp.IsBadRequest(err)
derp.IsClientError(err)
derp.IsServerError(err)  // any 5xx code
derp.IsTimeout(err) // a 408, 504, or 524 code, an expired context, or a network deadline
```

### Built-In and Published Reporters

The package includes a default reporter.  At startup, pass any objects that implement the `Reporter` interface to `derp.SetReporters()`, which replaces the whole list in a single atomic swap.

* `reporters.JSON` writes each error report to the standard error stream as indented JSON (this package)
* [`derp-mongo`](https://github.com/EmissarySocial/emissary/tree/main/tools/derp-mongo) writes error reports to a MongoDB database (part of Emissary)
* [`derp-zerolog`](https://github.com/benpate/derp-zerolog) writes error reports to the [zerolog](https://github.com/rs/zerolog) logging package

## Checking Your Calls

Two mistakes compile without complaint: a `location` that names the wrong function, and an option written without its parentheses. [`derp-lint`](cmd/derp-lint/README.md) reports both, and corrects them with `-fix`.

```sh
go install github.com/benpate/derp/cmd/derp-lint@latest
derp-lint ./...
```

## Pull Requests Welcome

Original versions of this library have been used in production on commercial applications for years, and the extra data collection has been a tremendous help for everyone involved.

I'm now open sourcing this library, and others, with hopes that you'll also benefit from a more robust error package.

Please use GitHub to make suggestions, pull requests, and enhancements. We're all in this together! 🤪
