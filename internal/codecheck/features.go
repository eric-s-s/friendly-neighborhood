package codecheck

import (
	"fmt"
	"path"
	"regexp"
	"strings"
)

// maximumFeatureValues is how many different pieces of example data one feature
// file may spell out before they should be moved into named fixtures.
const maximumFeatureValues = 8

var (
	featureStepLine = regexp.MustCompile(`^\s*(Given|When|Then|And|But|\*)\s`)
	quotedValue     = regexp.MustCompile(`"([^"]+)"`)
)

// FeatureFile is the part of a Gherkin file that rules inspect.
type FeatureFile struct {
	Path  string
	Steps []FeatureStep
}

// FeatureStep is one step and the values quoted in it.
type FeatureStep struct {
	Line int
	// Keyword is Given, When or Then. And, But and * take the one they continue.
	Keyword string
	Values  []string
}

func parseFeature(filePath, content string) FeatureFile {
	feature := FeatureFile{Path: filePath}
	keyword := ""
	for index, line := range strings.Split(content, "\n") {
		match := featureStepLine.FindStringSubmatch(line)
		if match == nil {
			continue
		}
		keyword = resolveKeyword(match[1], keyword)
		feature.Steps = append(feature.Steps, FeatureStep{Line: index + 1, Keyword: keyword, Values: quotedValues(line)})
	}
	return feature
}

func resolveKeyword(keyword, previous string) string {
	switch keyword {
	case "And", "But", "*":
		return previous
	}
	return keyword
}

func quotedValues(line string) []string {
	var values []string
	for _, match := range quotedValue.FindAllStringSubmatch(line, -1) {
		values = append(values, match[1])
	}
	return values
}

// CheckFeatureSize limits how much example data a feature file spells out in
// its Given and When steps.
func CheckFeatureSize(repository Repository) []Violation {
	var violations []Violation
	for _, feature := range repository.FeatureFiles {
		if count := len(exampleData(feature)); count > maximumFeatureValues {
			violations = append(violations, Violation{
				Path:    feature.Path,
				Line:    1,
				Message: fmt.Sprintf("spells out %d different values, more than %d: move them into named fixtures", count, maximumFeatureValues),
			})
		}
	}
	return violations
}

func exampleData(feature FeatureFile) map[string]bool {
	values := map[string]bool{}
	for _, step := range feature.Steps {
		if step.Keyword != "Then" {
			addAll(values, step.Values)
		}
	}
	return values
}

func addAll(set map[string]bool, values []string) {
	for _, value := range values {
		set[value] = true
	}
}

// CheckHardcodedFeatureValues stops step definitions from repeating a value
// that a feature beside them quotes. Such a value should reach the step as a
// parameter; one that is really part of the page, such as a form field's name,
// should be a named constant.
func CheckHardcodedFeatureValues(repository Repository) []Violation {
	valuesByDirectory := featureValuesByDirectory(repository.FeatureFiles)
	var violations []Violation
	for _, file := range repository.GoFiles {
		if file.IsTest() {
			violations = append(violations, hardcodedValues(file, valuesByDirectory[path.Dir(file.Path)])...)
		}
	}
	return violations
}

func hardcodedValues(file GoFile, featureValues map[string]bool) []Violation {
	var violations []Violation
	for _, literal := range stringLiterals(file.Syntax, isConstantDeclaration) {
		if featureValues[literal.value] {
			violations = append(violations, file.violation(literal.node, "%q is hardcoded from a feature file: take it as a step parameter, or name it as a constant if it is part of the page", literal.value))
		}
	}
	return violations
}

func featureValuesByDirectory(features []FeatureFile) map[string]map[string]bool {
	valuesByDirectory := map[string]map[string]bool{}
	for _, feature := range features {
		directory := path.Dir(feature.Path)
		if valuesByDirectory[directory] == nil {
			valuesByDirectory[directory] = map[string]bool{}
		}
		for _, step := range feature.Steps {
			addAll(valuesByDirectory[directory], step.Values)
		}
	}
	return valuesByDirectory
}
