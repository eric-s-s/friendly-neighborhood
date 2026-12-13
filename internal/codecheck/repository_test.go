package codecheck

import (
	"strings"
	"testing"
	"testing/fstest"
)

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
