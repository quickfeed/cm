package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadEnvCourseName(t *testing.T) {
	const (
		common = "YEAR=2026\nCOURSE=dat520\n"
		want   = "Distributed Systems"
	)
	tests := []struct {
		name    string
		envFile string
		wantErr bool
	}{
		{name: "CourseName", envFile: common + "COURSE_NAME=\"Distributed Systems\"\n"},
		{name: "LegacyName", envFile: common + "NAME=\"Distributed Systems\"\n"},
		{name: "BothLegacyFirst", envFile: "NAME=old\n" + common + "COURSE_NAME=\"Distributed Systems\"\n"},
		{name: "Missing", envFile: common, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			setupCourse(t, map[string]string{".env": tt.envFile})
			t.Setenv("COURSE_NAME", "")
			t.Setenv("NAME", "LAPTOP") // as set by WSL; must be ignored
			err := loadEnv()
			if (err != nil) != tt.wantErr {
				t.Fatalf("loadEnv() error = %v, want error: %t", err, tt.wantErr)
			}
			if !tt.wantErr && name() != want {
				t.Errorf("name() = %q, want %q", name(), want)
			}
		})
	}
}

func TestInitEnv(t *testing.T) {
	setupCourse(t, map[string]string{"README.md": ""})
	initEnv([]string{"-year", "2026", "-course", "dat520", "-course-name", "Distributed Systems"})
	got, err := os.ReadFile(filepath.Join(gitRoot, ".env"))
	if err != nil {
		t.Fatal(err)
	}
	want := `BOT_USER=helpbot
COURSE=dat520
COURSE_NAME="Distributed Systems"
DISCORD_JOIN_URL=
WEBSITE_REPO=$COURSE.github.io
YEAR=2026
`
	if string(got) != want {
		t.Errorf(".env = %q, want %q", got, want)
	}
}
