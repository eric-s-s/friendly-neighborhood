package codecheck

import (
	"fmt"
	"reflect"
	"strings"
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
	want := []FeatureStep{
		{Line: 3, Keyword: "Given", Values: []string{"carol", "hunter2"}},
		{Line: 4, Keyword: "Given"},
		{Line: 5, Keyword: "Then"},
		{Line: 6, Keyword: "Then", Values: []string{"dave"}},
	}
	if !reflect.DeepEqual(feature.Steps, want) {
		test.Errorf("got %+v, want %+v", feature.Steps, want)
	}
}

func TestCheckFeatureSize(test *testing.T) {
	repository := parse(test, map[string]string{
		"at_limit.feature":   featureWithNeighbors(maximumFeatureValues),
		"over_limit.feature": featureWithNeighbors(maximumFeatureValues + 1),
	})
	expectLocations(test, CheckFeatureSize(repository), "over_limit.feature:1")
}

// featureWithNeighbors mentions each neighbor twice, to show that repeats
// aren't counted, and checks one unrelated value, to show that outcomes aren't.
func featureWithNeighbors(count int) string {
	var feature strings.Builder
	for number := range count {
		fmt.Fprintf(&feature, "Given a neighbor \"neighbor %d\"\n", number)
		fmt.Fprintf(&feature, "When I greet \"neighbor %d\"\n", number)
	}
	feature.WriteString("Then I should see \"Hello\"\n")
	return feature.String()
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
