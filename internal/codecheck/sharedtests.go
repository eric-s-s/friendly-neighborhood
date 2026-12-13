package codecheck

import (
	"go/ast"
	"path"
)

const testingInfrastructureFile = "testing_infrastructure_test.go"

// CheckSharedTestFunctions requires a function used by several test files in a
// package to live in that package's testing infrastructure file.
func CheckSharedTestFunctions(repository Repository) []Violation {
	var violations []Violation
	for _, file := range repository.GoFiles {
		if file.IsTest() && path.Base(file.Path) != testingInfrastructureFile {
			violations = append(violations, sharedFunctions(file, namesNeededByOtherTests(file, repository))...)
		}
	}
	return violations
}

func sharedFunctions(file GoFile, neededNames map[string]bool) []Violation {
	var violations []Violation
	for _, function := range functions(file) {
		if name := function.Name.Name; neededNames[name] {
			violations = append(violations, file.violation(function, "%s is used by other test files: move it to %s", name, testingInfrastructureFile))
		}
	}
	return violations
}

// functions returns the functions declared in file, leaving out methods.
func functions(file GoFile) []*ast.FuncDecl {
	var found []*ast.FuncDecl
	for _, declaration := range file.Syntax.Decls {
		if function, isFunction := declaration.(*ast.FuncDecl); isFunction && function.Recv == nil {
			found = append(found, function)
		}
	}
	return found
}

// namesNeededByOtherTests returns the names that the other test files in
// file's package use without declaring them.
func namesNeededByOtherTests(file GoFile, repository Repository) map[string]bool {
	names := map[string]bool{}
	for _, other := range repository.GoFiles {
		if other.Path != file.Path && isTestInSamePackage(file, other) {
			collectUndeclaredNames(other, names)
		}
	}
	return names
}

func isTestInSamePackage(file, other GoFile) bool {
	return other.IsTest() && packageKey(other) == packageKey(file)
}

// packageKey tells apart packages that share a directory, such as auth and
// auth_test.
func packageKey(file GoFile) string {
	return path.Join(path.Dir(file.Path), file.Syntax.Name.Name)
}

func collectUndeclaredNames(file GoFile, names map[string]bool) {
	for _, identifier := range file.Syntax.Unresolved {
		names[identifier.Name] = true
	}
}
