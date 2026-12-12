package codecheck

import (
	"path"
	"regexp"
	"strings"
)

var (
	featureStepLine = regexp.MustCompile(`^\s*(Given|When|Then|And|But|\*)\s`)
	quotedValue     = regexp.MustCompile(`"([^"]+)"`)
)

// FeatureFile is the part of a Gherkin file that rules inspect.
type FeatureFile struct {
	Path string
	// Values are the strings quoted in the file's steps.
	Values []string
}

func parseFeature(filePath, content string) FeatureFile {
	feature := FeatureFile{Path: filePath}
	for _, line := range strings.Split(content, "\n") {
		if featureStepLine.MatchString(line) {
			feature.Values = append(feature.Values, quotedValues(line)...)
		}
	}
	return feature
}

func quotedValues(line string) []string {
	var values []string
	for _, match := range quotedValue.FindAllStringSubmatch(line, -1) {
		values = append(values, match[1])
	}
	return values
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
		for _, value := range feature.Values {
			valuesByDirectory[directory][value] = true
		}
	}
	return valuesByDirectory
}
