package codecheck

import (
	"slices"
	"testing"
)

func TestStringLiterals(test *testing.T) {
	repository := parse(test, map[string]string{"main.go": `package main

import "fmt"

const greeting = "hello"

func main() { fmt.Println("world", 42) }
`})
	syntax := repository.GoFiles[0].Syntax

	if got := literalValues(stringLiterals(syntax, skipNothing)); !slices.Equal(got, []string{"hello", "world"}) {
		test.Errorf("without skipping: got %q", got)
	}
	if got := literalValues(stringLiterals(syntax, isConstantDeclaration)); !slices.Equal(got, []string{"world"}) {
		test.Errorf("skipping constants: got %q", got)
	}
}

func literalValues(literals []stringLiteral) []string {
	var values []string
	for _, literal := range literals {
		values = append(values, literal.value)
	}
	return values
}
