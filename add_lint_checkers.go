package main

import (
	"bytes"
	"embed"
	"encoding/json"
	"flag"
	"fmt"
	"go/parser"
	"go/token"
	"html/template"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

func addLintCheckers(args []string) {
	fs := flag.NewFlagSet(addLintCheckersCmd, flag.ExitOnError)
	labsFlag := fs.String("labs", "", labsFlagUsage)

	if err := fs.Parse(args); err != nil {
		exitErr(err, "Error parsing flags")
	}
	labs, err := labsFromFlag(*labsFlag)
	if err != nil {
		exitErr(err, "Error selecting labs")
	}
	if err := generateLintCheckers(labs); err != nil {
		exitErr(err, "Error generating linter test")
	}
}

// generateLintCheckers adds or updates the linter_qf_test.go file in the given labs.
func generateLintCheckers(labs []string) error {
	for _, lab := range labs {
		dir := labPath(lab)
		if isLintDisabled(dir) {
			fmt.Printf("Skipping %s (lint disabled in assignment.json)\n", lab)
			continue
		}
		hasGoFiles, err := hasNonTestGoFiles(lab)
		if err != nil {
			return err
		}
		if !hasGoFiles {
			fmt.Printf("Skipping %s (no non-test Go files found)\n", lab)
			continue
		}
		fmt.Printf("Updating %q in %s\n", lintFile, courseRepoPath(dir))
		if err := generateGoFromTemplate(dir, lintFile, lintTmplFile, linterTmplFS); err != nil {
			return err
		}
	}
	return nil
}

// Assignment represents the structure of assignment.json file
type Assignment struct {
	DisableLint bool `json:"disable-lint"`
}

// isLintDisabled checks if lint is disabled for the given directory
// by reading the assignment.json file and checking the disable-lint flag.
func isLintDisabled(dir string) bool {
	assignmentPath := filepath.Join(dir, "assignment.json")
	data, err := os.ReadFile(assignmentPath)
	if err != nil {
		// If we can't read the assignment.json file, assume lint is not disabled
		return false
	}

	var assignment Assignment
	if err := json.Unmarshal(data, &assignment); err != nil {
		// If we can't parse the JSON, assume lint is not disabled
		return false
	}
	return assignment.DisableLint
}

// hasNonTestGoFiles returns true if the given lab contains at least one .go file
// that doesn't end with "_test.go", ignoring directories not searched by labFiles.
func hasNonTestGoFiles(lab string) (bool, error) {
	files, err := labFiles(lab, func(name string) bool {
		return filepath.Ext(name) == ".go" && !strings.HasSuffix(name, "_test.go")
	})
	return len(files) > 0, err
}

type GoTemplateConfig struct {
	Package string
	Lab     string
}

//go:embed linter_qf_test.tmpl
var linterTmplFS embed.FS

const (
	lintTmplFile = "linter_qf_test.tmpl"
	lintFile     = "linter_qf_test.go"
)

func firstPathElem(path string) string {
	i := strings.Index(path, string(os.PathSeparator))
	if i < 0 {
		return path
	}
	return path[0:i]
}

func generateGoFromTemplate(dir, file, tmplFile string, tmplFS fs.FS) error {
	tmpl, err := template.ParseFS(tmplFS, tmplFile)
	if err != nil {
		return err
	}
	relDir, err := filepath.Rel(gitRoot, dir)
	if err != nil {
		return err
	}
	config := &GoTemplateConfig{
		Package: packageName(dir, file),
		Lab:     firstPathElem(relDir),
	}
	var b bytes.Buffer
	if err := tmpl.Execute(&b, config); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dir, file), b.Bytes(), 0o644)
}

// packageName returns the package name of the first Go file in the given directory,
// ignoring the generated file, since it may have an outdated package name.
// If no Go files are found, the base directory name is returned.
// If the directory name starts with a number, it's prefixed with "lab".
func packageName(dir, generatedFile string) string {
	noPkg := ensureValidPackageName(filepath.Base(dir))
	entries, err := os.ReadDir(dir)
	if err != nil {
		return noPkg
	}
	for _, entry := range entries {
		if filepath.Ext(entry.Name()) == ".go" && entry.Name() != generatedFile {
			filePath := filepath.Join(dir, entry.Name())
			fset := token.NewFileSet()
			// parse only the package clause of the file
			f, err := parser.ParseFile(fset, filePath, nil, parser.PackageClauseOnly)
			if err != nil {
				// if we can't parse the file, try the next one
				continue
			}
			return ensureValidPackageName(f.Name.Name)
		}
	}
	return noPkg
}

// ensureValidPackageName ensures the package name is valid by prefixing with "lab"
// if the name starts with a number.
func ensureValidPackageName(name string) string {
	if len(name) > 0 && name[0] >= '0' && name[0] <= '9' {
		return "lab" + name
	}
	return name
}
