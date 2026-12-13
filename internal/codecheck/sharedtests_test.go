package codecheck

import "testing"

func TestCheckSharedTestFunctions(test *testing.T) {
	repository := parse(test, map[string]string{
		"auth/users_test.go": `package auth

func shared() {}
func usedOnlyHere() { shared() }
func sameNameAsVariable() { usedOnlyHere() }
func sameNameAsMethod() {}
`,
		"auth/sessions_test.go": `package auth

func expectSession() {
	shared()
	inInfrastructure()
	sameNameAsVariable := 1
	_ = sameNameAsVariable
	store.sameNameAsMethod()
}
`,
		"auth/" + testingInfrastructureFile: `package auth

func inInfrastructure() {}
`,
		"auth/sessions.go": `package auth

func usesProductionCode() { usedOnlyHere() }
`,
		"server/server_test.go": `package server

func differentPackage() { usedOnlyHere() }
`,
	})
	expectLocations(test, CheckSharedTestFunctions(repository), "auth/users_test.go:3")
}
