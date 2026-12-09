package derp

// Report takes ANY error (hopefully a derp error) and attempts to report it
// via all configured error reporting mechanisms.  A reporter that panics is skipped.
func Report(err error) {

	// If the error is NOT nil, then send "Report" to each installed reporter.
	if NotNil(err) {
		globalReporters.report(err)
	}
}

// ReportFunc executes the provided function and reports any error that occurs.
// This is useful with `defer` statements, preventing the underlying function
// from being executed before the deferred call. A nil function is skipped.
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
