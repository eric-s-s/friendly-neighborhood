package codecheck

import "testing"

func TestCheckTemplatePaths(test *testing.T) {
	repository := parse(test, map[string]string{
		"server.go": `package server

//go:embed templates/home.html
var pattern = "templates/*.html"
var extension = ".html"
var contentType = "text/html"
var named = "templates/layout.html"
`,
		"server_test.go": `package server

var named = "home.html"
`,
	})
	expectLocations(test, CheckTemplatePaths(repository), "server.go:7")
}
