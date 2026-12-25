package main

import (
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// setupSync creates a course with the per-year repositories,
// and returns the path to the per-year directory.
func setupSync(t *testing.T) string {
	t.Helper()
	if _, err := exec.LookPath("rsync"); err != nil {
		t.Skip("rsync not installed")
	}
	files := courseFiles()
	maps.Copy(files, map[string]string{
		// keep in sync with the example in README.md
		".rsync-filter-assignments": `- .*
- *_sol.*
- *_sol_test.go
- *_qf_test.go
- readme_tmpl.md
- tests.json
- /Justfile*
- /tools.*
- /website/
`,
		".rsync-filter-tests":       "- .*\n- *_sol.*\n- readme_tmpl.md\n- README.md\n- /Justfile*\n- /website/\n",
		".rsync-filter-website":     "- /drafts/\n",
		"Justfile":                  "instructor\n",
		"Justfile.student":          "student\n",
		".pull_request_template.md": "template\n",
		"shared/doc.md":             "COURSE_ORG\n",
		"1bank/bank.go":             "//go:build !solution\n\npackage bank\n",
		"1bank/bank_sol.go":         "//go:build solution\n\npackage bank\n",
		"1bank/bank_solver.go":      "package bank\n",
		"website/index.md":          "COURSE_NAME\n",
		"website/drafts/x.md":       "draft\n",
	})
	delete(files, "1bank/bank_qf_test.go")
	delete(files, "1bank/cipher/cipher_qf_test.go")
	setupCourse(t, files)
	// the absolute path to the kit is also valid in the per-year repositories
	goMod := strings.Replace(files["go.mod"], "./.kit", filepath.Join(gitRoot, ".kit"), 1)
	writeFiles(t, gitRoot, map[string]string{"go.mod": goMod})

	yearDir := repoHome()
	for _, repo := range courseRepos {
		writeFiles(t, filepath.Join(yearDir, repo), nil)
		if out, err := exec.Command("git", "init", "-q", repoPath(repo)).CombinedOutput(); err != nil {
			t.Fatalf("git init: %v\n%s", err, out)
		}
	}
	writeFiles(t, yearDir, map[string]string{
		"assignments/1bank/removed.go": "package bank\n",
		"assignments/3paxos/paxos.go":  "//go:build !solution\n\npublished\n",
		"assignments/3paxos/README.md": "COURSE_NAME\n",
		// no assignment.json, and no longer in the course repository
		"assignments/2archived/x.go": "package x\n",
		"tests/3paxos/paxos.go":      "published\n",
	})
	return yearDir
}

func TestSync(t *testing.T) {
	yearDir := setupSync(t)
	s := &syncer{repos: []string{"assignments", "tests", "website"}, generate: true}
	if err := s.run([]string{"1bank"}); err != nil {
		t.Fatal(err)
	}
	got := readFiles(t, yearDir)
	want := []string{
		"assignments/.github/pull_request_template.md",
		"assignments/1bank/README.md",
		"assignments/1bank/assignment.json",
		"assignments/1bank/bank.go",
		"assignments/1bank/bank_solver.go",
		"assignments/1bank/cipher/README.md",
		"assignments/1bank/cipher/cipher.go",
		"assignments/1bank/old/old.go",
		"assignments/1bank/plain/plain_test.go",
		"assignments/2archived/x.go",
		"assignments/3paxos/README.md",
		"assignments/3paxos/paxos.go",
		"assignments/Justfile",
		"assignments/go.mod",
		"assignments/shared/doc.md",
		"tests/1bank/assignment.json",
	}
	names := slices.Sorted(maps.Keys(got))
	if len(names) < len(want) || !slices.Equal(names[:len(want)], want) {
		t.Errorf("files = %q, want prefix %q", names, want)
	}
	for name, content := range map[string]string{
		"assignments/1bank/bank.go": "package bank\n",
		// labs that are not selected must not be changed
		"assignments/3paxos/paxos.go":  "//go:build !solution\n\npublished\n",
		"assignments/3paxos/README.md": "COURSE_NAME\n",
		"assignments/Justfile":         "student\n",
		"assignments/shared/doc.md":    "dat520-2026\n",
		"tests/3paxos/paxos.go":        "published\n",
		"website/index.md":             "Distributed Systems\n",
	} {
		if got[name] != content {
			t.Errorf("%s = %q, want %q", name, got[name], content)
		}
	}
	if _, found := got["tests/1bank/tests.json"]; !found {
		t.Error("tests.json was not synced")
	}
	if plan := got["website/lab-plan.md"]; !strings.Contains(plan, "3paxos") {
		t.Errorf("incomplete lab plan:\n%s", plan)
	}
	if _, found := got["website/drafts/x.md"]; found {
		t.Error("excluded website file was synced")
	}
}

func TestSyncLeavesFilesUnchanged(t *testing.T) {
	tests := []struct {
		name    string
		sync    syncer
		labs    []string
		setup   func(t *testing.T)
		wantErr string
	}{
		{name: "DryRun", sync: syncer{repos: courseRepos, dryRun: true}, labs: []string{"all"}},
		{name: "NoRepo", sync: syncer{generate: true}, labs: []string{"1bank"}, wantErr: "select at least one"},
		{name: "NoLabs", sync: syncer{repos: courseRepos, generate: true}, wantErr: "no labs selected"},
		{name: "WebsiteLabs", sync: syncer{repos: []string{"website"}}, labs: []string{"1bank"}, wantErr: "unexpected arguments"},
		{name: "UnknownLab", sync: syncer{repos: courseRepos, generate: true}, labs: []string{"1bank", "x"}, wantErr: "unknown labs: x"},
		{
			name: "MissingFilter", sync: syncer{repos: courseRepos, generate: true}, labs: []string{"1bank"}, wantErr: "missing filter file",
			setup: func(t *testing.T) {
				if err := os.Remove(filepath.Join(gitRoot, ".rsync-filter-assignments")); err != nil {
					t.Fatal(err)
				}
			},
		},
		{
			name: "MissingRepo", sync: syncer{repos: courseRepos, generate: true}, labs: []string{"1bank"}, wantErr: "does not exist",
			setup: func(t *testing.T) { t.Setenv("YEAR", "2027") },
		},
		{
			name: "InvalidYear", sync: syncer{repos: courseRepos, generate: true}, labs: []string{"1bank"}, wantErr: "invalid $YEAR",
			setup: func(t *testing.T) { t.Setenv("YEAR", "") },
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			setupSync(t)
			if tt.setup != nil {
				tt.setup(t)
			}
			parent := filepath.Dir(gitRoot)
			before := readFiles(t, parent)
			err := tt.sync.run(tt.labs)
			if tt.wantErr == "" && err != nil {
				t.Fatal(err)
			}
			if tt.wantErr != "" && (err == nil || !strings.Contains(err.Error(), tt.wantErr)) {
				t.Errorf("run() error = %v, want %q", err, tt.wantErr)
			}
			if changed := changedFiles(before, readFiles(t, parent)); len(changed) > 0 {
				t.Errorf("unexpected changes: %q", changed)
			}
		})
	}
}

func TestSyncCompileError(t *testing.T) {
	yearDir := setupSync(t)
	writeFiles(t, gitRoot, map[string]string{"1bank/bank_solver.go": "package bank\n\nvar x int = \"\"\n"})
	before := readFiles(t, yearDir)
	s := &syncer{repos: courseRepos, generate: true}
	if err := s.run([]string{"1bank"}); err == nil || !strings.Contains(err.Error(), "failed for 1bank") {
		t.Errorf("run() error = %v, want compile error", err)
	}
	if changed := changedFiles(before, readFiles(t, yearDir)); len(changed) > 0 {
		t.Errorf("unexpected changes: %q", changed)
	}
}

func TestCopySolutionFiles(t *testing.T) {
	setupCourse(t, map[string]string{
		"lab1/assignment.json":      "{}",
		"lab1/a.go":                 "package a\n",
		"lab1/a_sol.go":             "//go:build solution\n\npackage a // solution\n",
		"lab1/sub/b_sol_test.go":    "package b\n",
		"lab1/sub/answers_sol.md":   "42\n",
		"lab1/sub/c_solver.go":      "package b\n",
		"lab1/.hidden/x_sol.go":     "package x\n",
		"lab2/assignment.json":      "{}",
		"lab2/a_sol.go":             "package a\n",
		"../2026/me-labs/lab1/a.go": "package a // mine\n",
	})
	if err := copySolutionFiles([]string{"lab1"}, repoPath("me-labs")); err != nil {
		t.Fatal(err)
	}
	want := map[string]string{
		"lab1/a.go":           "package a // solution\n",
		"lab1/sub/b_test.go":  "package b\n",
		"lab1/sub/answers.md": "42\n",
	}
	if got := readFiles(t, repoPath("me-labs")); !maps.Equal(got, want) {
		t.Errorf("files = %q, want %q", got, want)
	}
}
