package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

const oldJustfile = `set dotenv-load
set script-interpreter := ["bash", "-euo", "pipefail"]
dest     := "../$YEAR"
username := ` + "`gh auth status`" + `

# Comment: not a recipe
[private]
@default:
    just --list

readme: (_generate "readme")
@website: (_check "website") readme && (msg "website")
    echo "indented: not a recipe"
_generate mode labs='':
    true
@hours *args:
    python3 hours.py
@lint path="a:b":
    golangci-lint run
`

func git(t *testing.T, args ...string) {
	t.Helper()
	args = append([]string{"-C", gitRoot, "-c", "user.name=test", "-c", "user.email=test@example.com", "-c", "commit.gpgsign=false"}, args...)
	if out, err := exec.Command("git", args...).CombinedOutput(); err != nil {
		t.Fatalf("git %q: %v\n%s", args, err, out)
	}
}

func TestRecipes(t *testing.T) {
	want := []string{"default", "readme", "website", "_generate", "hours", "lint"}
	if got := recipes([]byte(oldJustfile)); !slices.Equal(got, want) {
		t.Errorf("recipes() = %q, want %q", got, want)
	}
}

func TestRemovedRecipes(t *testing.T) {
	setupCourse(t, map[string]string{courseJustfileName: "@lint:\n    golangci-lint run\n"})
	got, err := removedRecipes([]byte(oldJustfile))
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"hours"}; !slices.Equal(got, want) {
		t.Errorf("removedRecipes() = %q, want %q", got, want)
	}
}

func TestWriteJustfile(t *testing.T) {
	generic := string(genericJustfile)
	tests := []struct {
		name    string
		file    string // name of existing file, if any
		content string
		commit  bool
		force   bool
		want    string
		wantErr string
	}{
		{name: "New", want: generic},
		{name: "UpToDate", file: "Justfile", content: generic, want: generic},
		{name: "Exists", file: "Justfile", content: oldJustfile, commit: true, want: oldJustfile, wantErr: "already exists"},
		{name: "Force", file: "Justfile", content: oldJustfile, commit: true, force: true, want: generic},
		{name: "ForceOtherName", file: ".justfile", content: oldJustfile, commit: true, force: true, want: generic},
		{name: "ForceUncommitted", file: "Justfile", content: oldJustfile, force: true, want: oldJustfile, wantErr: "uncommitted changes"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			files := map[string]string{courseJustfileName: "course\n"}
			if tt.file != "" {
				files[tt.file] = tt.content
			}
			setupCourse(t, files)
			git(t, "init", "-q")
			if tt.commit {
				git(t, "add", ".")
				git(t, "commit", "-qm", "initial")
			}

			err := writeJustfile(tt.force)
			if tt.wantErr == "" && err != nil {
				t.Fatal(err)
			}
			if tt.wantErr != "" && (err == nil || !strings.Contains(err.Error(), tt.wantErr)) {
				t.Errorf("writeJustfile() error = %v, want %q", err, tt.wantErr)
			}
			file := tt.file
			if file == "" {
				file = justfileName
			}
			got := readFiles(t, gitRoot)
			if got[file] != tt.want {
				t.Errorf("%s = %q, want %q", file, got[file], tt.want)
			}
			if len(got) != 2 || got[courseJustfileName] != "course\n" {
				t.Errorf("unexpected changes to other files: %q", got)
			}
		})
	}
}

func TestFindJustfileInvalid(t *testing.T) {
	const outside = "outside\n"
	t.Run("Multiple", func(t *testing.T) {
		setupCourse(t, map[string]string{"Justfile": oldJustfile, ".justfile": oldJustfile})
		git(t, "init", "-q")
		git(t, "add", ".")
		git(t, "commit", "-qm", "initial")
		if err := writeJustfile(true); err == nil || !strings.Contains(err.Error(), "multiple") {
			t.Errorf("writeJustfile() error = %v, want multiple files error", err)
		}
		for file, content := range readFiles(t, gitRoot) {
			if content != oldJustfile {
				t.Errorf("%s was changed", file)
			}
		}
	})
	t.Run("Symlink", func(t *testing.T) {
		setupCourse(t, map[string]string{"../shared.just": outside})
		if err := os.MkdirAll(gitRoot, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink("../shared.just", filepath.Join(gitRoot, justfileName)); err != nil {
			t.Fatal(err)
		}
		git(t, "init", "-q")
		git(t, "add", ".")
		git(t, "commit", "-qm", "initial")
		if err := writeJustfile(true); err == nil || !strings.Contains(err.Error(), "not a regular file") {
			t.Errorf("writeJustfile() error = %v, want not a regular file error", err)
		}
		if got := readFiles(t, filepath.Dir(gitRoot))["shared.just"]; got != outside {
			t.Errorf("symlink target was changed to %q", got)
		}
	})
}
