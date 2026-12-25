package main

import (
	"bytes"
	_ "embed"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

const (
	justfileName       = "Justfile"
	courseJustfileName = "course.just"
)

//go:embed Justfile
var genericJustfile []byte

// justRecipe matches the first line of a recipe in a Justfile, but not assignments and settings.
var justRecipe = regexp.MustCompile(`(?m)^@?([a-zA-Z_][a-zA-Z0-9_-]*)([ \t][^:\n]*)?:([^=]|$)`)

// initJustfile writes the generic Justfile to the root of the course repository.
// An existing Justfile that differs is only replaced if the -force flag is set.
// Course-specific recipes belong in course.just, which is never changed.
//
// Run with the following command:
//
//	cm init-justfile [-force]
func initJustfile(args []string) {
	fs := flag.NewFlagSet(initJustfileCmd, flag.ExitOnError)
	force := fs.Bool("force", false, "Replace an existing Justfile")
	if err := fs.Parse(args); err != nil {
		exitErr(err, "Error parsing flags")
	}
	if err := writeJustfile(*force); err != nil {
		exitErr(err, "Error initializing Justfile")
	}
}

func writeJustfile(force bool) error {
	name, err := findJustfile()
	if err != nil {
		return err
	}
	path := filepath.Join(gitRoot, name)
	old, err := os.ReadFile(path)
	switch {
	case errors.Is(err, os.ErrNotExist):
		fmt.Printf("Creating %s\n", path)
		return os.WriteFile(path, genericJustfile, 0o644)
	case err != nil:
		return err
	case bytes.Equal(old, genericJustfile):
		fmt.Printf("%s is up to date\n", path)
		return nil
	}

	removed, err := removedRecipes(old)
	if err != nil {
		return err
	}
	if len(removed) > 0 {
		fmt.Printf("Recipes in %s that are neither in the generic Justfile nor in %s:\n  %s\n",
			name, courseJustfileName, strings.Join(removed, " "))
	}
	if !force {
		return fmt.Errorf("%s already exists; move the recipes to keep to %s, and use -force to replace it", path, courseJustfileName)
	}
	// Only replace a committed file, so that it can be restored.
	status, err := exec.Command("git", "-C", gitRoot, "status", "--porcelain", "--ignored", "--", name).Output()
	if err != nil {
		return fmt.Errorf("failed to get git status of %s: %w", path, err)
	}
	if len(status) > 0 {
		return fmt.Errorf("%s has uncommitted changes; commit it before replacing it", path)
	}
	fmt.Printf("Replacing %s\n", path)
	return os.WriteFile(path, genericJustfile, 0o644)
}

// findJustfile returns the name of the Justfile in the course repository, or the default
// name if there is none. The just command ignores case and accepts a leading dot,
// but fails if there is more than one candidate. A symbolic link is rejected,
// since writing to it would change a file that may be outside the repository.
func findJustfile() (string, error) {
	entries, err := os.ReadDir(gitRoot)
	if err != nil {
		return "", err
	}
	var found []string
	for _, entry := range entries {
		if !strings.EqualFold(strings.TrimPrefix(entry.Name(), "."), justfileName) {
			continue
		}
		if !entry.Type().IsRegular() {
			return "", fmt.Errorf("%s is not a regular file", filepath.Join(gitRoot, entry.Name()))
		}
		found = append(found, entry.Name())
	}
	switch len(found) {
	case 0:
		return justfileName, nil
	case 1:
		return found[0], nil
	}
	return "", fmt.Errorf("found multiple Justfiles in %s: %s; keep only one", gitRoot, strings.Join(found, " "))
}

// removedRecipes returns the recipes in the old Justfile that would no longer be available
// if it is replaced. Recipes with a leading underscore are helpers and thus ignored.
func removedRecipes(old []byte) ([]string, error) {
	course, err := os.ReadFile(filepath.Join(gitRoot, courseJustfileName))
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return nil, err
	}
	available := append(recipes(genericJustfile), recipes(course)...)
	return slices.DeleteFunc(recipes(old), func(recipe string) bool {
		return strings.HasPrefix(recipe, "_") || slices.Contains(available, recipe)
	}), nil
}

func recipes(justfile []byte) []string {
	var names []string
	for _, match := range justRecipe.FindAllSubmatch(justfile, -1) {
		names = append(names, string(match[1]))
	}
	return names
}
