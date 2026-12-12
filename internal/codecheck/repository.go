// Package codecheck enforces this repository's coding conventions that
// off-the-shelf linters can't. Each rule takes a parsed Repository and returns
// the places that break it.
package codecheck

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"path"
	"regexp"
	"strings"
)

// Violation is one place that breaks a rule.
type Violation struct {
	Path    string
	Line    int
	Message string
}

func (violation Violation) String() string {
	return fmt.Sprintf("%s:%d: %s", violation.Path, violation.Line, violation.Message)
}

// Repository is the parsed source that rules inspect.
type Repository struct {
	GoFiles      []GoFile
	FeatureFiles []FeatureFile
}

// GoFile is one parsed Go source file.
type GoFile struct {
	Path      string
	Syntax    *ast.File
	positions *token.FileSet
}

// IsTest reports whether the file is only compiled by go test.
func (file GoFile) IsTest() bool {
	return strings.HasSuffix(file.Path, "_test.go")
}

func (file GoFile) violation(node ast.Node, format string, details ...any) Violation {
	return Violation{
		Path:    file.Path,
		Line:    file.positions.Position(node.Pos()).Line,
		Message: fmt.Sprintf(format, details...),
	}
}

// ignoredDirectory matches hidden directories, but not the root ".".
var ignoredDirectory = regexp.MustCompile(`^(\..+|vendor|testdata)$`)

// LoadRepository parses every Go and Gherkin file under root.
func LoadRepository(root fs.FS) (Repository, error) {
	var repository Repository
	err := fs.WalkDir(root, ".", func(filePath string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() {
			return skipIgnoredDirectory(filePath)
		}
		return repository.load(root, filePath)
	})
	return repository, err
}

func skipIgnoredDirectory(directory string) error {
	if ignoredDirectory.MatchString(path.Base(directory)) {
		return fs.SkipDir
	}
	return nil
}

func (repository *Repository) load(root fs.FS, filePath string) error {
	switch path.Ext(filePath) {
	case ".go":
		return repository.loadGoFile(root, filePath)
	case ".feature":
		return repository.loadFeatureFile(root, filePath)
	}
	return nil
}

func (repository *Repository) loadGoFile(root fs.FS, filePath string) error {
	content, err := fs.ReadFile(root, filePath)
	if err != nil {
		return err
	}
	positions := token.NewFileSet()
	syntax, err := parser.ParseFile(positions, filePath, content, parser.SkipObjectResolution)
	if err != nil {
		return err
	}
	repository.GoFiles = append(repository.GoFiles, GoFile{Path: filePath, Syntax: syntax, positions: positions})
	return nil
}

func (repository *Repository) loadFeatureFile(root fs.FS, filePath string) error {
	content, err := fs.ReadFile(root, filePath)
	if err != nil {
		return err
	}
	repository.FeatureFiles = append(repository.FeatureFiles, parseFeature(filePath, string(content)))
	return nil
}
