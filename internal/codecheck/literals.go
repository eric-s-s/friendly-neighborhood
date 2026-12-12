package codecheck

import (
	"go/ast"
	"go/token"
	"strconv"
)

// stringLiteral is a quoted string in Go source, with its quotes removed.
type stringLiteral struct {
	node  ast.Node
	value string
}

// stringLiterals returns the strings under root, ignoring import paths and any
// subtree for which skip returns true.
func stringLiterals(root ast.Node, skip func(ast.Node) bool) []stringLiteral {
	var literals []stringLiteral
	ast.Inspect(root, func(node ast.Node) bool {
		if _, isImport := node.(*ast.ImportSpec); isImport || skip(node) {
			return false
		}
		if value, isString := stringValue(node); isString {
			literals = append(literals, stringLiteral{node: node, value: value})
		}
		return true
	})
	return literals
}

func stringValue(node ast.Node) (string, bool) {
	literal, isLiteral := node.(*ast.BasicLit)
	if !isLiteral || literal.Kind != token.STRING {
		return "", false
	}
	value, err := strconv.Unquote(literal.Value)
	return value, err == nil
}

func skipNothing(ast.Node) bool {
	return false
}

func isConstantDeclaration(node ast.Node) bool {
	declaration, isDeclaration := node.(*ast.GenDecl)
	return isDeclaration && declaration.Tok == token.CONST
}
