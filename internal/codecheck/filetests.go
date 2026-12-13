package codecheck

import (
	"go/ast"
	"strings"
)

// CheckFileTests requires every Go file containing functions to have a
// matching _test.go file beside it.
func CheckFileTests(repository Repository) []Violation {
	paths := goFilePaths(repository)
	var violations []Violation
	for _, file := range repository.GoFiles {
		wantedPath := strings.TrimSuffix(file.Path, ".go") + "_test.go"
		if needsTest(file) && !paths[wantedPath] {
			violations = append(violations, file.violation(file.Syntax, "has no tests: add %s", wantedPath))
		}
	}
	return violations
}

func goFilePaths(repository Repository) map[string]bool {
	paths := map[string]bool{}
	for _, file := range repository.GoFiles {
		paths[file.Path] = true
	}
	return paths
}

func needsTest(file GoFile) bool {
	if file.IsTest() {
		return false
	}
	for _, declaration := range file.Syntax.Decls {
		if _, isFunction := declaration.(*ast.FuncDecl); isFunction {
			return true
		}
	}
	return false
}
