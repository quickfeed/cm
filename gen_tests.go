package main

import (
	"flag"
	"fmt"
)

// genTests generates all test files for the selected labs: first the linter tests,
// then the main tests (which depend on the linter tests), and finally tests.json.
//
// Run with the following command:
//
//	cm gen-tests -labs "lab1 lab2"
func genTests(args []string) {
	fs := flag.NewFlagSet(genTestsCmd, flag.ExitOnError)
	labsFlag := fs.String("labs", "", labsFlagUsage)
	view := fs.Bool("view", false, "Show the JSON output of the generated tests.json files")
	if err := fs.Parse(args); err != nil {
		exitErr(err, "Error parsing flags")
	}
	labs, err := labsFromFlag(*labsFlag)
	if err != nil {
		exitErr(err, "Error selecting labs")
	}
	if err := generateTests(labs, *view); err != nil {
		exitErr(err, "Error generating tests")
	}
}

func generateTests(labs []string, view bool) error {
	if err := generateLintCheckers(labs); err != nil {
		return fmt.Errorf("failed to generate linter tests: %w", err)
	}
	if err := generateMainTests(labs); err != nil {
		return fmt.Errorf("failed to generate main tests: %w", err)
	}
	return generateTestsJSON(labs, "go", view)
}
