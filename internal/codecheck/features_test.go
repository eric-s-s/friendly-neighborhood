package codecheck

import (
	"slices"
	"testing"
)

func TestParseFeature(test *testing.T) {
	feature := parseFeature("login.feature", `Feature: Logging in as "nobody"
  Scenario: Success
    Given a neighbor "carol" with password "hunter2"
    And I am not logged in
    Then I should see ""
    But not "dave"
`)
	if want := []string{"carol", "hunter2", "dave"}; !slices.Equal(feature.Values, want) {
		test.Errorf("got %q, want %q", feature.Values, want)
	}
}

func TestCheckHardcodedFeatureValues(test *testing.T) {
	const steps = `package features

const fieldName = "username"

var greeted = "carol"
var unrelated = "dave"
`
	repository := parse(test, map[string]string{
		"features/login.feature": "Given a neighbor \"carol\"\nThen I should see a \"username\" field",
		"features/steps_test.go": steps,
		"other/other_test.go":    steps,
	})
	expectLocations(test, CheckHardcodedFeatureValues(repository), "features/steps_test.go:5")
}
