package codecheck

import (
	"path"
	"regexp"
	"strings"
)

// vagueWord matches words that could describe any code at all. A file that
// needs one is usually a collection of unrelated things.
var vagueWord = regexp.MustCompile(`^(helpers?|utils?|utility|utilities|tools)$`)

// CheckFileNames requires Go and feature files to be named for what they do.
// Package names are checked by revive, in .golangci.yml.
func CheckFileNames(repository Repository) []Violation {
	var violations []Violation
	for _, filePath := range filePaths(repository) {
		if word := findVagueWord(path.Base(filePath)); word != "" {
			violations = append(violations, Violation{
				Path:    filePath,
				Line:    1,
				Message: "file name contains \"" + word + "\": name the file for what it does",
			})
		}
	}
	return violations
}

func filePaths(repository Repository) []string {
	var paths []string
	for _, file := range repository.GoFiles {
		paths = append(paths, file.Path)
	}
	for _, file := range repository.FeatureFiles {
		paths = append(paths, file.Path)
	}
	return paths
}

// findVagueWord returns the first vague word in fileName, or "" if it has none.
func findVagueWord(fileName string) string {
	for _, word := range splitWords(fileName) {
		if vagueWord.MatchString(strings.ToLower(word)) {
			return word
		}
	}
	return ""
}
