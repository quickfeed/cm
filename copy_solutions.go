package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
)

// solutionSuffix matches the suffix of the first part of a solution file's name,
// e.g., rot13_sol.go and rot13_sol_test.go, but not rot13_solver.go.
var solutionSuffix = regexp.MustCompile(`_sol([._])`)

// copySolutions copies the solution files for the selected labs to a student
// repository, without the _sol suffix and the solution build tags. For example,
// cipher/rot13_sol.go is copied to cipher/rot13.go.
//
// Run with the following command:
//
//	cm copy-solutions -labs <lab> [-repo <repo>]
//
// The repository is assumed to be the GitHub username-labs repository,
// unless the -repo flag is set.
func copySolutions(args []string) {
	fs := flag.NewFlagSet(copySolutionsCmd, flag.ExitOnError)
	labsFlag := fs.String("labs", "", labsFlagUsage)
	repo := fs.String("repo", "", "Repository to copy to (default: GitHub username-labs)")
	if err := fs.Parse(args); err != nil {
		exitErr(err, "Error parsing flags")
	}
	if err := loadEnv(); err != nil {
		exitErr(err, "Error loading environment variables")
	}
	labs, err := resolveLabs([]string{*labsFlag})
	if err != nil {
		exitErr(err, "Error selecting labs")
	}
	if *repo == "" {
		*repo = githubUsername() + "-labs"
	}
	if err := copySolutionFiles(labs, repoPathExists(*repo)); err != nil {
		exitErr(err, "Error copying solutions")
	}
}

func copySolutionFiles(labs []string, dest string) error {
	for _, lab := range labs {
		files, err := labFiles(lab, solutionSuffix.MatchString)
		if err != nil {
			return err
		}
		for _, file := range files {
			relPath, err := filepath.Rel(gitRoot, file)
			if err != nil {
				return err
			}
			name := solutionSuffix.ReplaceAllString(filepath.Base(file), "$1")
			target := filepath.Join(dest, filepath.Dir(relPath), name)
			content, err := os.ReadFile(file)
			if err != nil {
				return err
			}
			if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
				return err
			}
			fmt.Printf("Copying %s to %s\n", relPath, target)
			if err := os.WriteFile(target, content, 0o644); err != nil {
				return err
			}
			if filepath.Ext(target) == ".go" {
				if err := removeSolutionTag(target); err != nil {
					return err
				}
			}
		}
	}
	return nil
}
