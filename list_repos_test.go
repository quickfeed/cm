package main

import (
	"os"
	"path/filepath"
	"testing"
)

// TestGetRepositoriesLargeCourse uses a stand-in for the gh command
// that respects the --limit flag for an organization with 250 repositories.
func TestGetRepositoriesLargeCourse(t *testing.T) {
	setupCourse(t, map[string]string{"README.md": ""})
	const script = `#!/bin/sh
limit=30
while [ $# -gt 0 ]; do
	[ "$1" = "--limit" ] && limit=$2
	shift
done
[ "$limit" -gt 250 ] && limit=250
i=1
sep="["
while [ $i -le "$limit" ]; do
	printf '%s{"name":"user%d-labs"}' "$sep" $i
	sep=","
	i=$((i + 1))
done
echo "]"
`
	bin := t.TempDir()
	if err := os.WriteFile(filepath.Join(bin, "gh"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))

	repos, err := getRepositories("dat520-2026")
	if err != nil {
		t.Fatal(err)
	}
	if len(repos) != 250 {
		t.Errorf("got %d repositories, want 250", len(repos))
	}
}
