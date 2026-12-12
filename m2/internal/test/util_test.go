package test_test

import (
	"errors"
	"os"
	"strings"
	"testing"

	"manage2/internal/test"
)

func TestWorkdir(t *testing.T) {
	workdir := test.Workdir(t)
	if workdir.Path == "" {
		t.Fatal("expected non-empty path for workdir")
	}
	if _, err := os.Stat(workdir.Path); errors.Is(err, os.ErrNotExist) {
		t.Fatalf("expected workdir to exist: %s", workdir.Path)
	}
}

func TestTouchFile(t *testing.T) {
	workdir := test.Workdir(t)
	fileName := "testfile.txt"

	filePath := workdir.Path + "/" + fileName

	if _, err := os.Stat(filePath); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("expected file to not exist: %s", filePath)
	}

	touchPath := workdir.TouchFile(fileName)
	if touchPath != filePath {
		t.Fatalf("expected path '%s', received: %s", filePath, filePath)
	}

	info, err := os.Stat(filePath)
	if err != nil {
		t.Fatalf("failed to stat file '%s': %v", filePath, err)
	}
	if info.Mode() != 0o644 {
		t.Fatalf("expected file mode '%o', received: %o", 0o644, info.Mode())
	}
}

func TestWriteFile(t *testing.T) {
	workdir := test.Workdir(t)

	testCases := []struct {
		name          string
		inputContent  string
		expectContent string
		mode          os.FileMode
	}{
		{
			name:          "empty-file.txt",
			inputContent:  "",
			expectContent: "",
			mode:          0o644,
		},
		{
			name:          "hello.txt",
			inputContent:  "Hello, world!",
			expectContent: "Hello, world!\n",
			mode:          0o644,
		},
		{
			name:          "script.sh",
			inputContent:  "#!/bin/sh\necho 'Hello, world!'",
			expectContent: "#!/bin/sh\necho 'Hello, world!'\n",
			mode:          0o755,
		},
		{
			name:          "newlines.txt",
			inputContent:  "\n\nLine 1\nLine 2\n\n",
			expectContent: "Line 1\nLine 2\n",
			mode:          0o644,
		},
		{
			name:          "spaces.txt",
			inputContent:  "  \t  \r  \n  ",
			expectContent: "",
			mode:          0o644,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			filePath := workdir.Path + "/" + tc.name

			if _, err := os.Stat(filePath); !errors.Is(err, os.ErrNotExist) {
				t.Fatalf("expected file to not exist: %s", filePath)
			}

			writePath := workdir.WriteFile(tc.name, tc.inputContent, tc.mode)
			if writePath != filePath {
				t.Fatalf("expected path '%s', received: %s", filePath, writePath)
			}

			data, err := os.ReadFile(filePath)
			if err != nil {
				t.Fatalf("failed to read file '%s': %v", filePath, err)
			}

			if string(data) != tc.expectContent {
				expected := strings.ReplaceAll(tc.expectContent, "\n", `\n`)
				received := strings.ReplaceAll(string(data), "\n", `\n`)
				t.Fatalf("expected content '%s', received: %s", expected, received)
			}

			info, err := os.Stat(filePath)
			if err != nil {
				t.Fatalf("failed to stat file '%s': %v", filePath, err)
			}
			if tc.mode != info.Mode() {
				t.Fatalf("expected file mode '%o', received: %o", tc.mode, info.Mode())
			}
		})
	}
}
