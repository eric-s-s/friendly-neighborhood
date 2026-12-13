package codecheck

import (
	"fmt"
	"slices"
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
