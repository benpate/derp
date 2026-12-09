package derp

import "github.com/benpate/derp/reporters"

// globalReporters is the process-wide list of reporters that are notified whenever Report() is called.
var globalReporters reporterList

// Reporters returns a copy of the current reporter list, so that a caller (usually a test)
// can replace the list and later restore it with SetReporters.
func Reporters() []Reporter {

	current := globalReporters.slice()

	// The result is a new slice (never nil), so the caller cannot write into the published list.
	result := make([]Reporter, len(current))
	copy(result, current)

	return result
}

// SetReporters replaces the reporter list in a single atomic swap, so a concurrently reported
// error never reaches an empty list. A nil reporter is left out.
func SetReporters(values ...Reporter) {
	globalReporters.Set(values...)
}

// init populates the default reporter list, so that derp reports errors out of the box.
func init() {

	// Start with the JSON reporter as the only item in the list.
	globalReporters.Set(reporters.JSON{})
}
