package main

import (
	"embed"
	"flag"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// addMainTests adds, updates, or removes main_qf_test.go files in the selected labs,
// or in the entire course repository if the -labs flag is omitted.
//
// Run with the following command:
//
//	cm add-main-tests [-labs "lab1 lab2"]
func addMainTests(args []string) {
	fs := flag.NewFlagSet(addMainTestsCmd, flag.ExitOnError)
	labsFlag := fs.String("labs", "", labsFlagUsage+" (default: entire repository)")
	if err := fs.Parse(args); err != nil {
		exitErr(err, "Error parsing flags")
	}
	if isFlagSet(fs, "labs") {
		labs, err := labsFromFlag(*labsFlag)
		if err != nil {
			exitErr(err, "Error selecting labs")
		}
		if err := generateMainTests(labs); err != nil {
			exitErr(err, "Error updating main tests")
		}
		return
	}
	if err := walkDir(gitRoot); err != nil {
		exitErr(err, "Error walking directory")
	}
}

//go:embed main_qf_test.tmpl
var mainTmplFS embed.FS

const (
	mainTmplFile = "main_qf_test.tmpl"
	mainFile     = "main_qf_test.go"
	qfTestSuffix = "_qf_test.go"
)

// generateMainTests adds, updates, or removes main_qf_test.go files in the given labs.
func generateMainTests(labs []string) error {
	for _, lab := range labs {
		files, err := labFiles(lab, func(name string) bool {
			return strings.HasSuffix(name, qfTestSuffix)
		})
		if err != nil {
			return err
		}
		if err := updateMainTests(files); err != nil {
			return err
		}
	}
	return nil
}

// walkDir walks the given path and checks for _qf_test.go files and
// adds or removes the main_qf_test.go file accordingly.
func walkDir(path string) error {
	var qfTests []string
	err := filepath.WalkDir(path, func(filePath string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !d.IsDir() && strings.HasSuffix(d.Name(), qfTestSuffix) {
			qfTests = append(qfTests, filePath)
		}
		return nil
	})
	if err != nil {
		return err
	}

	return updateMainTests(qfTests)
}

// updateMainTests adds, updates, or removes the main_qf_test.go file
// in each directory with at least one of the given _qf_test.go files.
func updateMainTests(qfTests []string) error {
	dirsWithQFTests := make(map[string][]string)
	for _, file := range qfTests {
		dir := filepath.Dir(file)
		dirsWithQFTests[dir] = append(dirsWithQFTests[dir], filepath.Base(file))
	}
	for _, dir := range slices.Sorted(maps.Keys(dirsWithQFTests)) {
		files := dirsWithQFTests[dir]
		if len(files) == 1 && files[0] == mainFile {
			// remove main_qf_test.go if there is no actual _qf_test.go files
			if err := removeMainTest(dir); err != nil {
				return err
			}
			continue
		}
		// update main_qf_test.go if there are at least one actual _qf_test.go files
		if err := updateMainTest(dir); err != nil {
			return err
		}
	}
	return nil
}

func removeMainTest(dir string) error {
	fmt.Printf("Removing %q from %s\n", mainFile, courseRepoPath(dir))
	return os.Remove(filepath.Join(dir, mainFile))
}

func updateMainTest(dir string) error {
	fmt.Printf("Updating %q in %s\n", mainFile, courseRepoPath(dir))
	return generateGoFromTemplate(dir, mainFile, mainTmplFile, mainTmplFS)
}
