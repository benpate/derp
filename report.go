package derp

// Report sends a non-nil error to every configured Reporter, and waits for each one to return.
// A reporter that panics is skipped.
func Report(err error) {

	// If the error is NOT nil, then send "Report" to each installed reporter.
	if NotNil(err) {
		globalReporters.report(err)
	}
}

// ReportFunc calls the function and reports the error that it returns.  A nil function is skipped.
// Use it with `defer`, which would otherwise call the function before the deferred Report runs.
func ReportFunc(fn func() error) {

	if fn == nil {
		return
	}

	Report(fn())
}

// ReportAndReturn reports an error to the logger
// and also returns it to the caller.
func ReportAndReturn(err error) error {
	Report(err)
	return err
}
