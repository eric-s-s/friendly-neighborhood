package codecheck

import (
	"go/ast"
	"path"
)

const routingDirectory = "internal/routing"

// CheckRoutes keeps route registration in one package, so that handlers don't
// also have to know which URLs they are served from.
func CheckRoutes(repository Repository) []Violation {
	var violations []Violation
	for _, file := range repository.GoFiles {
		if !file.IsTest() && path.Dir(file.Path) != routingDirectory {
			violations = append(violations, routeRegistrations(file)...)
		}
	}
	return violations
}

func routeRegistrations(file GoFile) []Violation {
	var violations []Violation
	ast.Inspect(file.Syntax, func(node ast.Node) bool {
		if isRouteRegistration(node) {
			violations = append(violations, file.violation(node, "registers a route: move it to %s", routingDirectory))
		}
		return true
	})
	return violations
}

func isRouteRegistration(node ast.Node) bool {
	call, isCall := node.(*ast.CallExpr)
	if !isCall {
		return false
	}
	method, isMethod := call.Fun.(*ast.SelectorExpr)
	return isMethod && (method.Sel.Name == "Handle" || method.Sel.Name == "HandleFunc")
}
