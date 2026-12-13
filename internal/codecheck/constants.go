package codecheck

import "go/ast"

// minimumConstantLength keeps constants such as "/" from matching by accident.
const minimumConstantLength = 3

// CheckRetypedConstants stops tests from repeating the value of a string
// constant that the code under test already names.
func CheckRetypedConstants(repository Repository) []Violation {
	constants := stringConstants(repository)
	var violations []Violation
	for _, file := range repository.GoFiles {
		if file.IsTest() {
			violations = append(violations, retypedConstants(file, constants)...)
		}
	}
	return violations
}

func retypedConstants(file GoFile, constants map[string]string) []Violation {
	var violations []Violation
	for _, literal := range stringLiterals(file.Syntax, skipNothing) {
		if name, isConstant := constants[literal.value]; isConstant {
			violations = append(violations, file.violation(literal.node, "%q retypes the constant %s: use the constant", literal.value, name))
		}
	}
	return violations
}

// stringConstants maps the value of each non-test string constant to its name.
func stringConstants(repository Repository) map[string]string {
	constants := map[string]string{}
	for _, file := range repository.GoFiles {
		if !file.IsTest() {
			collectConstants(file, constants)
		}
	}
	return constants
}

func collectConstants(file GoFile, constants map[string]string) {
	ast.Inspect(file.Syntax, func(node ast.Node) bool {
		if isConstantDeclaration(node) {
			for _, specification := range node.(*ast.GenDecl).Specs {
				collectConstant(file, specification.(*ast.ValueSpec), constants)
			}
		}
		return true
	})
}

func collectConstant(file GoFile, specification *ast.ValueSpec, constants map[string]string) {
	for index, expression := range specification.Values {
		value, isString := stringValue(expression)
		if isString && len(value) >= minimumConstantLength {
			constants[value] = file.Syntax.Name.Name + "." + specification.Names[index].Name
		}
	}
}
