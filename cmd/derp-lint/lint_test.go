package main

import (
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"
)

func TestLocationAnalyzer(t *testing.T) {
	analysistest.RunWithSuggestedFixes(t, analysistest.TestData(), locationAnalyzer, "location")
}

func TestLocationAnalyzer_Strict(t *testing.T) {

	locationStrict = true
	defer func() { locationStrict = false }()

	analysistest.Run(t, analysistest.TestData(), locationAnalyzer, "strict")
}

func TestOptionAnalyzer(t *testing.T) {
	analysistest.RunWithSuggestedFixes(t, analysistest.TestData(), optionAnalyzer, "option")
}

func TestOptionAnalyzer_SkipsDerp(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), optionAnalyzer, "github.com/benpate/derp")
}
