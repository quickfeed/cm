package main

import (
	"cmp"
	"errors"
	"flag"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
)

// allLabs selects every active lab when passed as the only name to the -labs flag.
const allLabs = "all"

const labsFlagUsage = "Labs to process, space separated, or \"all\" for every active lab"

// activeLabs returns the names of the active labs in the course, sorted by name.
//
// A lab is a top-level directory with an assignment.json file. Hidden directories
// and symbolic links are ignored. If $LAB_PATTERN is set, the directory name must
// also match this glob pattern, e.g., "[1-9]*".
func activeLabs() ([]string, error) {
	pattern := cmp.Or(os.Getenv("LAB_PATTERN"), "*")
	if _, err := path.Match(pattern, ""); err != nil {
		return nil, fmt.Errorf("invalid LAB_PATTERN %q: %w", pattern, err)
	}
	labs, err := labDirs(gitRoot)
	if err != nil {
		return nil, err
	}
	return slices.DeleteFunc(labs, func(lab string) bool {
		matched, _ := path.Match(pattern, lab)
		return !matched
	}), nil
}

// labDirs returns the names of all top-level directories in root with an
// assignment.json file, sorted by name.
func labDirs(root string) ([]string, error) {
	entries, err := os.ReadDir(root)
	if err != nil {
		return nil, err
	}
	var labs []string
	for _, entry := range entries {
		// entry.IsDir is false for symbolic links
		if !entry.IsDir() || strings.HasPrefix(entry.Name(), ".") {
			continue
		}
		info, err := os.Stat(filepath.Join(root, entry.Name(), assignmentFile))
		if err == nil && info.Mode().IsRegular() {
			labs = append(labs, entry.Name())
		}
	}
	return labs, nil
}

// resolveLabs expands and validates the selected lab names. All names must refer to
// active labs. A trailing slash is accepted to support shell completion.
// Only the special name "all" may resolve to an empty list.
func resolveLabs(names []string) ([]string, error) {
	active, err := activeLabs()
	if err != nil {
		return nil, err
	}
	names = strings.Fields(strings.Join(names, " "))
	if len(names) == 0 {
		return nil, errors.New("no labs selected")
	}
	if len(names) == 1 && names[0] == allLabs {
		return active, nil
	}
	var labs, unknown []string
	for _, name := range names {
		lab := strings.TrimSuffix(name, "/")
		if !slices.Contains(active, lab) {
			unknown = append(unknown, name)
		} else if !slices.Contains(labs, lab) {
			labs = append(labs, lab)
		}
	}
	if len(unknown) > 0 {
		return nil, fmt.Errorf("unknown labs: %s (active labs: %s)", strings.Join(unknown, " "), strings.Join(active, " "))
	}
	return labs, nil
}

// labsFromFlag resolves the value of a -labs flag, after loading the
// .env file, if any, since it may define $LAB_PATTERN.
func labsFromFlag(value string) ([]string, error) {
	if envFile := envFilePath(); exists(envFile) {
		if err := load(envFile); err != nil {
			return nil, err
		}
	}
	return resolveLabs([]string{value})
}

// isFlagSet returns true if the named flag was given on the command line. This is used
// to distinguish an omitted -labs flag from an empty selection, which is an error.
func isFlagSet(flags *flag.FlagSet, name string) (found bool) {
	flags.Visit(func(f *flag.Flag) { found = found || f.Name == name })
	return found
}

// labPath returns the absolute path to the given lab.
func labPath(lab string) string {
	return filepath.Join(gitRoot, lab)
}

// labFiles returns the files in the given lab whose name is accepted by match.
// Hidden directories and node_modules are not searched.
func labFiles(lab string, match func(name string) bool) ([]string, error) {
	var files []string
	root := labPath(lab)
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if path != root && (strings.HasPrefix(d.Name(), ".") || d.Name() == "node_modules") {
				return filepath.SkipDir
			}
			return nil
		}
		if d.Type().IsRegular() && match(d.Name()) {
			files = append(files, path)
		}
		return nil
	})
	return files, err
}
