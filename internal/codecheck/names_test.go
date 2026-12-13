package codecheck

import "testing"

func TestCheckNamesFindsEveryKindOfDeclaration(test *testing.T) {
	repository := parse(test, map[string]string{"main.go": `package main

type server struct {
	mu int
}

func (s *server) login(
	w int,
	request int,
) (ok bool) {
	var b int
	const n = 1
	c, cookie := 1, 2
	for i := range 3 {
	}
	for _, v := range []int{} {
	}
	visit := func(r int) {}
	w = 2
	return
}
`})
	expectLocations(test, CheckNames(repository),
		"main.go:4", "main.go:7", "main.go:8", "main.go:10", "main.go:11",
		"main.go:12", "main.go:13", "main.go:14", "main.go:16", "main.go:18")
}

func TestNameProblem(test *testing.T) {
	cases := map[string]bool{
		"request":       true,
		"userID":        true,
		"id":            true,
		"err":           true,
		"ctx":           true,
		"_":             true,
		"address":       true, // contains "addr", but not as a word
		"t":             false,
		"ok":            false,
		"mux":           false,
		"loginResp":     false,
		"bufferSrc":     false,
		"HTTPReq":       false,
		"addrOfService": false,
	}
	for name, isAllowed := range cases {
		if problem := nameProblem(name); (problem == "") != isAllowed {
			test.Errorf("nameProblem(%q) = %q, want allowed: %v", name, problem, isAllowed)
		}
	}
}
