package codecheck

import "testing"

func TestCheckFileTests(test *testing.T) {
	repository := parse(test, map[string]string{
		"tested.go":          "package main\nfunc tested() {}",
		"tested_test.go":     "package main",
		"untested.go":        "package main\nfunc untested() {}",
		"only_types.go":      "package main\ntype neighbor struct{}",
		"other/tested.go":    "package other\nfunc tested() {}",
		"other/solo_test.go": "package other\nfunc helper() {}",
	})
	expectLocations(test, CheckFileTests(repository), "untested.go:1", "other/tested.go:1")
}
