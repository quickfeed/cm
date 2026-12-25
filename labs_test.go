package main

import (
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

const (
	qfTestTmpl = "package %s\n\nimport \"testing\"\n\nfunc init() { scores.Add(%s, 1, 1) }\n\nfunc %[2]s(t *testing.T) { t.Fatal(\"must not run\") }\n"
	staleMain  = "package stale\n"
	oldTests   = "outdated\n"
)

// setupCourse creates a course repository in a temporary directory with the given files
// and lets the global gitRoot refer to it for the duration of the test.
func setupCourse(t *testing.T, files map[string]string) {
	t.Helper()
	oldRoot := gitRoot
	t.Cleanup(func() { gitRoot = oldRoot })
	gitRoot = filepath.Join(t.TempDir(), "course")

	t.Setenv("COURSE", "dat520")
	t.Setenv("COURSE_NAME", "Distributed Systems")
	t.Setenv("YEAR", "2026")
	t.Setenv("COURSE_ORG", "dat520-2026")
	t.Setenv("LAB_PATTERN", "")

	writeFiles(t, gitRoot, files)
}

func writeFiles(t *testing.T, root string, files map[string]string) {
	t.Helper()
	for name, content := range files {
		path := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

// readFiles returns the content of all files in root, except in .git directories.
func readFiles(t *testing.T, root string) map[string]string {
	t.Helper()
	files := make(map[string]string)
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() && d.Name() == ".git" {
			return filepath.SkipDir
		}
		if !d.Type().IsRegular() {
			return nil
		}
		b, err := os.ReadFile(path)
		rel, _ := filepath.Rel(root, path)
		files[rel] = string(b)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return files
}

// changedFiles returns the sorted names of files that were added, changed or removed.
func changedFiles(before, after map[string]string) []string {
	changed := make(map[string]bool)
	for name, content := range before {
		if got, ok := after[name]; !ok || got != content {
			changed[name] = true
		}
	}
	for name := range after {
		if _, ok := before[name]; !ok {
			changed[name] = true
		}
	}
	return slices.Sorted(maps.Keys(changed))
}

func assignmentJSON(order int, name string) string {
	return fmt.Sprintf(`{"order": %d, "name": %q, "title": "Title %s", "deadline": "2026-02-01T23:59:00"}`, order, name, name)
}

// courseFiles returns a course with two selected labs (1bank, 7bench), an unselected
// lab (3paxos), nested packages, and a hidden archive with a copy of a lab.
func courseFiles() map[string]string {
	const readme = "# Title\n\n## Introduction\n\nText.\n"
	return map[string]string{
		"go.mod": "module dat520\n\ngo 1.24\n\nrequire github.com/quickfeed/quickfeed/kit v0.0.0\n\nreplace github.com/quickfeed/quickfeed/kit => ./.kit\n",
		// minimal stand-in for the score and sh packages used by the generated files
		".kit/go.mod": "module github.com/quickfeed/quickfeed/kit\n\ngo 1.24\n",
		".kit/sh/sh.go": `package sh

func RunningWithSolution() bool         { return false }
func Output(cmd string) (string, error) { return "", nil }
`,
		".kit/score/score.go": `package score

import (
	"fmt"
	"os"
	"reflect"
	"runtime"
	"strings"
	"testing"
)

type T struct{ *testing.T }

func (*T) Recover() {}
func (*T) Dec()     {}

type Registry struct{ lines []string }

func NewRegistry() *Registry { return &Registry{} }

func (r *Registry) Add(fn any, max, weight int) {
	name := runtime.FuncForPC(reflect.ValueOf(fn).Pointer()).Name()
	name = name[strings.LastIndex(name, ".")+1:]
	r.lines = append(r.lines, fmt.Sprintf("{\"TestName\":%q,\"MaxScore\":%d,\"Weight\":%d}", name, max, weight))
}
func (r *Registry) Max(t *testing.T) *T { return &T{t} }
func (r *Registry) Validate() error     { return nil }
func (r *Registry) PrintTestInfo() {
	if os.Getenv("SCORE_INIT") != "" {
		fmt.Println(strings.Join(r.lines, "\n"))
		os.Exit(0)
	}
}
`,
		"website/index.md": "# Course\n",

		"1bank/assignment.json":          assignmentJSON(1, "1bank"),
		"1bank/readme_tmpl.md":           readme,
		"1bank/bank.go":                  "package bank\n",
		"1bank/bank_qf_test.go":          fmt.Sprintf(qfTestTmpl, "bank", "TestBank"),
		"1bank/cipher/cipher.go":         "package cipher\n",
		"1bank/cipher/cipher_qf_test.go": fmt.Sprintf(qfTestTmpl, "cipher", "TestCipher"),
		"1bank/cipher/readme_tmpl.md":    readme,
		// the last graded test was removed from this package
		"1bank/old/old.go":          "package old\n",
		"1bank/old/main_qf_test.go": staleMain,
		// a failing test in a package without graded tests must not be run
		"1bank/plain/plain_test.go": "package plain\n\nimport \"testing\"\n\nfunc TestPlain(t *testing.T) { t.Fatal(\"must not run\") }\n",
		"1bank/.old/x_qf_test.go":   "package x\n",
		"1bank/.old/readme_tmpl.md": readme,

		// no Go code and thus no tests
		"7bench/assignment.json": assignmentJSON(7, "7bench"),
		"7bench/readme_tmpl.md":  readme,
		"7bench/tests.json":      oldTests,

		// no Go code outside of ignored directories
		"7bench/.old/x.go":           "package x\n",
		"7bench/node_modules/x/x.go": "package x\n",

		"3paxos/assignment.json":  assignmentJSON(3, "3paxos"),
		"3paxos/readme_tmpl.md":   readme,
		"3paxos/paxos.go":         "package paxos\n",
		"3paxos/paxos_qf_test.go": fmt.Sprintf(qfTestTmpl, "paxos", "TestPaxos"),
		"3paxos/tests.json":       oldTests,

		".archive/1bank/assignment.json":       assignmentJSON(1, "1bank"),
		".archive/1bank/readme_tmpl.md":        readme,
		".archive/1bank/bank_qf_test.go":       "package bank\n",
		".archive/1bank/empty/main_qf_test.go": staleMain,
	}
}

func TestResolveLabs(t *testing.T) {
	setupCourse(t, map[string]string{
		"lab1/assignment.json":         "{}",
		"lab2/assignment.json":         "{}",
		"template/assignment.json":     "{}",
		"doc/README.md":                "",
		".old/assignment.json":         "{}",
		"../outside/assignment.json":   "{}",
		"lab1/package/assignment.json": "{}",
	})
	if err := os.Symlink("lab1", filepath.Join(gitRoot, "link")); err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		name    string
		pattern string
		labs    []string
		want    []string
		wantErr string
	}{
		{name: "One", labs: []string{"lab2"}, want: []string{"lab2"}},
		{name: "KeepOrder", labs: []string{"lab2 lab1"}, want: []string{"lab2", "lab1"}},
		{name: "SeparateArgs", labs: []string{"lab1", "lab2"}, want: []string{"lab1", "lab2"}},
		{name: "DuplicateAndSlash", labs: []string{"lab1/", "lab1"}, want: []string{"lab1"}},
		{name: "All", labs: []string{"all"}, want: []string{"lab1", "lab2", "template"}},
		{name: "AllWithPattern", pattern: "lab*", labs: []string{"all"}, want: []string{"lab1", "lab2"}},
		{name: "AllNoMatch", pattern: "x*", labs: []string{"all"}, want: []string{}},
		{name: "NotInPattern", pattern: "lab*", labs: []string{"template"}, wantErr: "unknown labs: template"},
		{name: "BadPattern", pattern: "[", labs: []string{"all"}, wantErr: "invalid LAB_PATTERN"},
		{name: "Unknown", labs: []string{"lab1", "lab3"}, wantErr: "unknown labs: lab3"},
		{name: "NotLab", labs: []string{"doc"}, wantErr: "unknown labs: doc"},
		{name: "Outside", labs: []string{"../outside"}, wantErr: "unknown labs: ../outside"},
		{name: "Nested", labs: []string{"lab1/package"}, wantErr: "unknown labs"},
		{name: "Hidden", labs: []string{".old"}, wantErr: "unknown labs"},
		{name: "Symlink", labs: []string{"link"}, wantErr: "unknown labs"},
		{name: "Root", labs: []string{"."}, wantErr: "unknown labs"},
		{name: "Empty", labs: []string{""}, wantErr: "no labs selected"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("LAB_PATTERN", tt.pattern)
			got, err := resolveLabs(tt.labs)
			if tt.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
					t.Fatalf("resolveLabs(%q) error = %v, want %q", tt.labs, err, tt.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if !slices.Equal(got, tt.want) {
				t.Errorf("resolveLabs(%q) = %q, want %q", tt.labs, got, tt.want)
			}
		})
	}
}

func TestGenerateTests(t *testing.T) {
	setupCourse(t, courseFiles())
	before := readFiles(t, gitRoot)
	if err := generateTests([]string{"1bank", "7bench"}, false); err != nil {
		t.Fatal(err)
	}
	after := readFiles(t, gitRoot)

	want := []string{
		"1bank/cipher/main_qf_test.go",
		"1bank/linter_qf_test.go",
		"1bank/main_qf_test.go",
		"1bank/old/main_qf_test.go", // removed
		"1bank/tests.json",
		"7bench/tests.json", // removed
	}
	if got := changedFiles(before, after); !slices.Equal(got, want) {
		t.Errorf("changed files = %q, want %q", got, want)
	}
	for _, removed := range []string{"1bank/old/main_qf_test.go", "7bench/tests.json"} {
		if _, found := after[removed]; found {
			t.Errorf("%s was not removed", removed)
		}
	}
	for _, test := range []string{"TestBank", "TestCipher", "Test0Lint"} {
		if !strings.Contains(after["1bank/tests.json"], test) {
			t.Errorf("tests.json is missing %s:\n%s", test, after["1bank/tests.json"])
		}
	}
	if main := after["1bank/cipher/main_qf_test.go"]; !strings.Contains(main, "generated for 1bank.") || !strings.Contains(main, "package cipher\n") {
		t.Errorf("unexpected main test:\n%s", main)
	}
}

func TestGenerateTestsCompileError(t *testing.T) {
	files := courseFiles()
	files["1bank/bank.go"] = "package bank\n\nvar x int = \"\"\n"
	files["1bank/tests.json"] = oldTests
	setupCourse(t, files)
	if err := generateTests([]string{"1bank"}, false); err == nil {
		t.Error("expected error for lab that does not compile")
	}
	if got := readFiles(t, gitRoot)["1bank/tests.json"]; got != oldTests {
		t.Errorf("tests.json was updated despite compile error:\n%s", got)
	}
}

func TestGenerateLabReadmes(t *testing.T) {
	setupCourse(t, courseFiles())
	before := readFiles(t, gitRoot)
	plan, err := planAssignments()
	if err != nil {
		t.Fatal(err)
	}
	if err := generateLabReadmes([]string{"1bank"}); err != nil {
		t.Fatal(err)
	}
	if err := writeLabPlan(plan); err != nil {
		t.Fatal(err)
	}
	after := readFiles(t, gitRoot)

	want := []string{"1bank/README.md", "1bank/cipher/README.md", "website/lab-plan.md"}
	if got := changedFiles(before, after); !slices.Equal(got, want) {
		t.Errorf("changed files = %q, want %q", got, want)
	}
	for _, lab := range []string{"1bank", "3paxos", "7bench"} {
		if n := strings.Count(after["website/lab-plan.md"], "[Title "+lab+"]"); n != 1 {
			t.Errorf("lab plan lists %s %d times, want 1:\n%s", lab, n, after["website/lab-plan.md"])
		}
	}
}

func TestLabPlanWithoutFirstLab(t *testing.T) {
	setupCourse(t, map[string]string{
		"website/index.md":      "",
		"lab2/assignment.json":  assignmentJSON(2, "lab2"),
		"lab2/readme_tmpl.md":   "# Lab\n",
		"notes/assignment.json": assignmentJSON(2, "notes"), // ignored without readme_tmpl.md
	})
	plan, err := planAssignments()
	if err != nil {
		t.Fatal(err)
	}
	if err := writeLabPlan(plan); err != nil {
		t.Fatal(err)
	}
	if got := readFiles(t, gitRoot)["website/lab-plan.md"]; !strings.HasPrefix(got, "# Lab Plan for 2026\n\n|") {
		t.Errorf("unexpected lab plan:\n%s", got)
	}
}

func TestLabPlanEmptyCourse(t *testing.T) {
	setupCourse(t, map[string]string{"website/index.md": ""})
	plan, err := planAssignments()
	if err != nil {
		t.Fatal(err)
	}
	if err := writeLabPlan(plan); err != nil {
		t.Fatal(err)
	}
	want := "# Lab Plan for 2026\n\nThere are no active labs.\n"
	if got := readFiles(t, gitRoot)["website/lab-plan.md"]; got != want {
		t.Errorf("lab plan = %q, want %q", got, want)
	}
}

func TestLabPlanDuplicateOrder(t *testing.T) {
	setupCourse(t, map[string]string{
		"lab1/assignment.json": assignmentJSON(1, "lab1"),
		"lab1/readme_tmpl.md":  "# Lab\n",
		"lab2/assignment.json": assignmentJSON(1, "lab2"),
		"lab2/readme_tmpl.md":  "# Lab\n",
	})
	if _, err := planAssignments(); err == nil || !strings.Contains(err.Error(), "lab1 and lab2") {
		t.Errorf("planAssignments() error = %v, want duplicate order error", err)
	}
}
