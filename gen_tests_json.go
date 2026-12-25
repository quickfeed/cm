package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

const (
	testsJSONFile = "tests.json"
	errMsg        = "No tests.json file generated"
)

// testCommands holds the test commands for supported languages.
// The language key should be lowercase.
var testCommands = map[string]string{
	// The -run flag matches no tests; packages without a score registry
	// would otherwise run their tests, despite SCORE_INIT being set.
	"go": "go test -v -tags solution -run ^$ ./...",
	"c#": "dotnet -v",
}

type score struct {
	TestName string
	MaxScore int
	Weight   int
}

// deduplicateScores returns a slice of unique score objects based on TestName.
func deduplicateScores(scores []score) []score {
	seenMap := make(map[string]score)
	for _, s := range scores {
		if _, exists := seenMap[s.TestName]; !exists {
			seenMap[s.TestName] = s
		}
	}
	uniqueScores := slices.Collect(maps.Values(seenMap))
	slices.SortFunc(uniqueScores, func(a, b score) int {
		return strings.Compare(a.TestName, b.TestName)
	})
	return uniqueScores
}

// formatCompactJSON formats the score slice as JSON with each test entry on a single line
func formatCompactJSON(scores []score) ([]byte, error) {
	var lines []string
	lines = append(lines, "[")

	for i, s := range scores {
		// Marshal each score object to a single line
		data, err := json.Marshal(s)
		if err != nil {
			return nil, err
		}

		line := "  " + string(data)
		if i < len(scores)-1 {
			line += ","
		}
		lines = append(lines, line)
	}

	lines = append(lines, "]")
	return []byte(strings.Join(lines, "\n") + "\n"), nil
}

func genTestsJSON(args []string) {
	fs := flag.NewFlagSet(genTestsJSONCmd, flag.ExitOnError)
	labsFlag := fs.String("labs", "", labsFlagUsage)
	view := fs.Bool("view", false, "Show the JSON output of the generated tests.json file")
	runnerLang := fs.String("runner", "go", "Test runner's programming language (default: go)")

	if err := fs.Parse(args); err != nil {
		exitErr(err, "Error parsing flags")
	}

	labs, err := labsFromFlag(*labsFlag)
	if err != nil {
		exitErr(err, errMsg)
	}
	if err := generateTestsJSON(labs, *runnerLang, *view); err != nil {
		exitErr(err, errMsg)
	}
}

// generateTestsJSON generates the tests.json file for each of the given labs.
// It returns an error if the tests of a lab cannot be compiled or initialized,
// in which case the lab's existing tests.json file is left untouched.
func generateTestsJSON(labs []string, runnerLang string, view bool) error {
	lang := strings.ToLower(runnerLang)
	testRunnerCmd, ok := testCommands[lang]
	if !ok {
		languages := slices.Collect(maps.Keys(testCommands))
		return fmt.Errorf("unsupported language %q, supported languages are: %v", lang, languages)
	}
	// We run the test command with the SCORE_INIT environment variable set to 1,
	// which will avoid running the tests and only initialize the score objects.
	if err := os.Setenv("SCORE_INIT", "1"); err != nil {
		return err
	}
	defer os.Unsetenv("SCORE_INIT")

	for _, lab := range labs {
		dir := labPath(lab)
		file := filepath.Join(dir, testsJSONFile)

		if lang == "go" {
			goFiles, err := labFiles(lab, func(name string) bool { return filepath.Ext(name) == ".go" })
			if err != nil {
				return err
			}
			if len(goFiles) == 0 {
				// go test fails if there are no packages
				if err := removeTestsJSON(lab, file); err != nil {
					return err
				}
				continue
			}
		}

		// Annoyingly, we need to run this with both -v and ./... to get the JSON output.
		// The ./... because some labs contain several subdirectories with tests.
		// Running without the -v flag, it will suppress the output and we won't get the JSON.
		scoreList, err := runCommandWithOutput[[]score](dir, strings.Split(testRunnerCmd, " ")...)
		if err != nil {
			return fmt.Errorf("%q failed for %s: %w (run it manually in the lab directory with SCORE_INIT=1 to debug)", testRunnerCmd, lab, err)
		}
		if len(scoreList) == 0 {
			if err := removeTestsJSON(lab, file); err != nil {
				return err
			}
			continue
		}

		scoreList = deduplicateScores(scoreList)
		// Use custom formatter to keep each test entry on a single line
		jsonData, err := formatCompactJSON(scoreList)
		if err != nil {
			return err
		}
		if err := os.WriteFile(file, jsonData, 0o644); err != nil {
			return err
		}
		fmt.Printf("Generated %s for %s\n", testsJSONFile, lab)
		if view {
			fmt.Print(string(jsonData))
		}
	}
	return nil
}

// removeTestsJSON removes an outdated tests.json file from a lab without tests.
func removeTestsJSON(lab, file string) error {
	fmt.Printf("No tests found for %s, skipping %s generation\n", lab, testsJSONFile)
	if !exists(file) {
		return nil
	}
	fmt.Printf("Removing outdated %s from %s\n", testsJSONFile, lab)
	return os.Remove(file)
}
