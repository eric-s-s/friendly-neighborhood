package codecheck

import "testing"

func TestCheckFileNames(test *testing.T) {
	repository := parse(test, map[string]string{
		"helpers_test.go":     "package main",
		"login_utils.go":      "package main",
		"loginHelper.go":      "package main",
		"utilities.go":        "package main",
		"tools.feature":       "Feature: Tools",
		"toolshed.go":         "package main",
		"sessions.go":         "package main",
		"login.feature":       "Feature: Logging in",
		"helpers/greeting.go": "package helpers", // revive checks packages
	})
	expectLocations(test, CheckFileNames(repository),
		"helpers_test.go:1", "login_utils.go:1", "loginHelper.go:1", "utilities.go:1", "tools.feature:1")
}
