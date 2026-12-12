package codecheck

import "regexp"

// namedTemplate matches a specific file, such as home.html, but not a pattern
// such as *.html or the bare extension.
var namedTemplate = regexp.MustCompile(`[\w-]\.html\b`)

// CheckTemplatePaths requires templates to be discovered from their directory
// instead of being listed by name in Go code.
func CheckTemplatePaths(repository Repository) []Violation {
	var violations []Violation
	for _, file := range repository.GoFiles {
		if !file.IsTest() {
			violations = append(violations, namedTemplates(file)...)
		}
	}
	return violations
}

func namedTemplates(file GoFile) []Violation {
	var violations []Violation
	for _, literal := range stringLiterals(file.Syntax, skipNothing) {
		if namedTemplate.MatchString(literal.value) {
			violations = append(violations, file.violation(literal.node, "%q names a template file: load templates from their directory", literal.value))
		}
	}
	return violations
}
