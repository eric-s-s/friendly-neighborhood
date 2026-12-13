package codecheck

import "testing"

func TestCheckRetypedConstants(test *testing.T) {
	repository := parse(test, map[string]string{
		"server/server.go": `package server

const (
	cookieName = "session"
	separator  = "/"
)

var fallback = "guest"
`,
		"server/server_test.go": `package server

var usesConstant = cookieName
var tooShort = "/"
var notConstant = "guest"
var retyped = "session"
`,
		"features/steps_test.go": `package features

const renamed = "session"
`,
	})
	expectLocations(test, CheckRetypedConstants(repository), "server/server_test.go:6", "features/steps_test.go:3")
}
