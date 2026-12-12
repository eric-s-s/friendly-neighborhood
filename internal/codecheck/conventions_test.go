package codecheck

import (
	"os"
	"testing"
)

// TestConventions applies every rule to this repository.
func TestConventions(test *testing.T) {
	repository, err := LoadRepository(os.DirFS("../.."))
	if err != nil {
		test.Fatal(err)
	}
	if len(repository.GoFiles) == 0 || len(repository.FeatureFiles) == 0 {
		test.Fatal("found no source to check: is the repository root still two directories up?")
	}

	rules := map[string]func(Repository) []Violation{
		"names are spelled out":                        CheckNames,
		"every file has tests":                         CheckFileTests,
		"tests use constants":                          CheckRetypedConstants,
		"steps take feature values as parameters":      CheckHardcodedFeatureValues,
		"features stay small":                          CheckFeatureSize,
		"routes are registered in the routing package": CheckRoutes,
		"templates are loaded by directory":            CheckTemplatePaths,
	}
	for name, check := range rules {
		test.Run(name, func(test *testing.T) {
			for _, violation := range check(repository) {
				test.Error(violation)
			}
		})
	}
}
