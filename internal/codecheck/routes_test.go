package codecheck

import "testing"

func TestCheckRoutes(test *testing.T) {
	const registersRoutes = `package example

func register(router *http.ServeMux) {
	router.Handle("/", nil)
	router.HandleFunc("/login", nil)
	router.ServeHTTP(nil, nil)
}
`
	repository := parse(test, map[string]string{
		"internal/server/server.go":      registersRoutes,
		"internal/server/server_test.go": registersRoutes,
		"internal/routing/routes.go":     registersRoutes,
	})
	expectLocations(test, CheckRoutes(repository), "internal/server/server.go:4", "internal/server/server.go:5")
}
