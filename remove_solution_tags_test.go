package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestRemoveSolutionTag(t *testing.T) {
	tests := []struct {
		name    string
		content string
		want    string
	}{
		{name: "FirstLine", content: "//go:build !solution\n\npackage a\n", want: "package a\n"},
		{name: "Positive", content: "//go:build solution\n\npackage a\n", want: "package a\n"},
		{name: "BelowComment", content: "// License\n\n//go:build solution\n\npackage a\n", want: "// License\n\npackage a\n"},
		{name: "NoEmptyLine", content: "//go:build solution\npackage a\n", want: "package a\n"},
		{name: "EndOfFile", content: "package a\n//go:build solution\n", want: "package a\n"},
		{name: "WindowsLineEndings", content: "// License\r\n\r\n//go:build !solution\r\n\r\npackage a\r\n", want: "// License\r\n\r\npackage a\r\n"},
		{name: "EndOfFileNoNewline", content: "package a\n//go:build solution", want: "package a\n"},
		{name: "OtherTag", content: "//go:build solution && linux\n\npackage a\n", want: "//go:build solution && linux\n\npackage a\n"},
		{name: "NoTag", content: "// License\n\npackage a\n", want: "// License\n\npackage a\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			file := filepath.Join(t.TempDir(), "a.go")
			if err := os.WriteFile(file, []byte(tt.content), 0o644); err != nil {
				t.Fatal(err)
			}
			if err := removeSolutionTag(file); err != nil {
				t.Fatal(err)
			}
			got, err := os.ReadFile(file)
			if err != nil {
				t.Fatal(err)
			}
			if string(got) != tt.want {
				t.Errorf("removeSolutionTag() = %q, want %q", got, tt.want)
			}
		})
	}
}
