package codecheck

import (
	"fmt"
	"slices"
	"strings"
	"testing"
	"testing/fstest"
)

// parse builds a Repository from file contents keyed by path.
func parse(test *testing.T, contents map[string]string) Repository {
	test.Helper()
	root := fstest.MapFS{}
	for filePath, content := range contents {
		root[filePath] = &fstest.MapFile{Data: []byte(content)}
	}
	repository, err := LoadRepository(root)
	if err != nil {
		test.Fatal(err)
	}
	return repository
}

// expectLocations asserts that violations are at exactly the wanted
// "path:line" locations.
func expectLocations(test *testing.T, violations []Violation, want ...string) {
	test.Helper()
	var got []string
	for _, violation := range violations {
		got = append(got, fmt.Sprintf("%s:%d", violation.Path, violation.Line))
	}
	slices.Sort(got)
	slices.Sort(want)
	if !slices.Equal(got, want) {
		test.Errorf("got violations at %q, want %q; details: %v", got, want, violations)
	}
}

func TestLoadRepositorySkipsIgnoredDirectories(test *testing.T) {
	repository := parse(test, map[string]string{
		"main.go":                "package main",
		"login.feature":          "Feature: Logging in",
		"README.md":              "not source",
		".cache/hidden.go":       "not even Go",
		"vendor/library/code.go": "not even Go",
		"testdata/broken.go":     "not even Go",
	})
	if len(repository.GoFiles) != 1 || len(repository.FeatureFiles) != 1 {
		test.Errorf("loaded %d Go and %d feature files, want 1 of each", len(repository.GoFiles), len(repository.FeatureFiles))
	}
}

func TestLoadRepositoryReportsUnparseableGo(test *testing.T) {
	root := fstest.MapFS{"broken.go": &fstest.MapFile{Data: []byte("not Go")}}
	if _, err := LoadRepository(root); err == nil || !strings.Contains(err.Error(), "broken.go") {
		test.Errorf("got error %v, want one naming broken.go", err)
	}
}

func TestViolationString(test *testing.T) {
	violation := Violation{Path: "main.go", Line: 7, Message: "is wrong"}
	if got := violation.String(); got != "main.go:7: is wrong" {
		test.Errorf("got %q", got)
	}
}
