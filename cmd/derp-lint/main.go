// Command derp-lint reports mistakes in calls to github.com/benpate/derp that the compiler accepts.
// Run it as `derp-lint ./...`, and add `-fix` to apply the corrections it suggests.
package main

import "golang.org/x/tools/go/analysis/multichecker"

func main() {
	multichecker.Main(locationAnalyzer, optionAnalyzer)
}
