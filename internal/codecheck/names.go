package codecheck

import (
	"go/ast"
	"go/token"
	"regexp"
	"strings"
)

const minimumNameLength = 3

var (
	camelCaseWord = regexp.MustCompile(`[A-Z]+[a-z0-9]*|[a-z0-9]+`)
	// acronymEnd finds where an acronym meets the next word, as in "HTTP|Request".
	acronymEnd = regexp.MustCompile(`([A-Z])([A-Z][a-z])`)
)

// abbreviations maps each banned abbreviation to what to write instead.
//
// "err" and "ctx" are deliberately absent: spelled out, they would shadow the
// built-in error type and the context package.
func abbreviations() map[string]string {
	return map[string]string{
		"addr":   "address",
		"arg":    "argument",
		"args":   "arguments",
		"attr":   "attribute",
		"attrs":  "attributes",
		"btn":    "button",
		"buf":    "buffer",
		"cfg":    "config",
		"cmd":    "command",
		"cnt":    "count",
		"conn":   "connection",
		"cur":    "current",
		"curr":   "current",
		"dest":   "destination",
		"dir":    "directory",
		"doc":    "document",
		"dst":    "destination",
		"elem":   "element",
		"env":    "environment",
		"idx":    "index",
		"img":    "image",
		"loc":    "location",
		"msg":    "message",
		"mux":    "router",
		"num":    "number",
		"obj":    "object",
		"opts":   "options",
		"param":  "parameter",
		"params": "parameters",
		"pkg":    "packageName",
		"pos":    "position",
		"prev":   "previous",
		"ptr":    "pointer",
		"pwd":    "password",
		"req":    "request",
		"res":    "result",
		"resp":   "response",
		"ret":    "result",
		"src":    "source",
		"srv":    "server",
		"stmt":   "statement",
		"str":    "text",
		"svc":    "service",
		"tmp":    "temporary",
		"tmpl":   "template",
		"usr":    "user",
		"val":    "value",
	}
}

// CheckNames requires variables, constants, parameters, receivers and struct
// fields to be spelled out rather than abbreviated.
func CheckNames(repository Repository) []Violation {
	var violations []Violation
	for _, file := range repository.GoFiles {
		for _, identifier := range declaredNames(file.Syntax) {
			if problem := nameProblem(identifier.Name); problem != "" {
				violations = append(violations, file.violation(identifier, "name %q %s", identifier.Name, problem))
			}
		}
	}
	return violations
}

// nameProblem explains what is wrong with name, or returns "" if it is fine.
func nameProblem(name string) string {
	if len(name) < minimumNameLength {
		return shortNameProblem(name)
	}
	return abbreviationProblem(name)
}

func shortNameProblem(name string) string {
	switch name {
	case "_", "id", "ID":
		return ""
	}
	return "is too short: use a descriptive word"
}

func abbreviationProblem(name string) string {
	for _, word := range splitWords(name) {
		if replacement, isBanned := abbreviations()[strings.ToLower(word)]; isBanned {
			return "is abbreviated: write \"" + replacement + "\" instead of \"" + word + "\""
		}
	}
	return ""
}

func splitWords(name string) []string {
	return camelCaseWord.FindAllString(acronymEnd.ReplaceAllString(name, "${1}_$2"), -1)
}

func declaredNames(root ast.Node) []*ast.Ident {
	var names []*ast.Ident
	ast.Inspect(root, func(node ast.Node) bool {
		names = append(names, namesDeclaredBy(node)...)
		return true
	})
	return names
}

func namesDeclaredBy(node ast.Node) []*ast.Ident {
	switch declaration := node.(type) {
	case *ast.Field: // parameters, results, receivers and struct fields
		return declaration.Names
	case *ast.ValueSpec: // var and const
		return declaration.Names
	}
	return namesDefinedBy(node)
}

// namesDefinedBy returns the names a := introduces, including in a range loop.
func namesDefinedBy(node ast.Node) []*ast.Ident {
	switch statement := node.(type) {
	case *ast.AssignStmt:
		return identifiersIfDefining(statement.Tok, statement.Lhs...)
	case *ast.RangeStmt:
		return identifiersIfDefining(statement.Tok, statement.Key, statement.Value)
	}
	return nil
}

func identifiersIfDefining(operator token.Token, expressions ...ast.Expr) []*ast.Ident {
	if operator != token.DEFINE {
		return nil
	}
	var identifiers []*ast.Ident
	for _, expression := range expressions {
		if identifier, isIdentifier := expression.(*ast.Ident); isIdentifier {
			identifiers = append(identifiers, identifier)
		}
	}
	return identifiers
}
