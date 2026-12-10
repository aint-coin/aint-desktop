package aint

import (
	"os"
	"path/filepath"
	"testing"
)

// TestJavaExecutableExplicitPath checks that an explicit path, or the stand-in
// the tests use, is taken as it is.
func TestJavaExecutableExplicitPath(t *testing.T) {
	previous := javaCommand
	t.Cleanup(func() { javaCommand = previous })

	stand := filepath.Join(t.TempDir(), "java")
	javaCommand = stand

	got, err := javaExecutable()
	if err != nil {
		t.Fatalf("javaExecutable: %v", err)
	}
	if got != stand {
		t.Errorf("java = %q, want %q", got, stand)
	}
}

// TestJavaExecutableFromJavaHome checks that JAVA_HOME is honoured, which is how
// a freshly installed JRE is found even when the running application still has
// the environment it was started with (no updated PATH).
func TestJavaExecutableFromJavaHome(t *testing.T) {
	previous := javaCommand
	t.Cleanup(func() { javaCommand = previous })
	javaCommand = "java"

	home := t.TempDir()
	bin := filepath.Join(home, "bin")
	if err := os.MkdirAll(bin, 0o755); err != nil {
		t.Fatal(err)
	}
	java := filepath.Join(bin, "java"+javaSuffix())
	if err := os.WriteFile(java, []byte("#!/bin/sh\n"), 0o755); err != nil {
		t.Fatal(err)
	}

	t.Setenv("JAVA_HOME", home)

	got, err := javaExecutable()
	if err != nil {
		t.Fatalf("javaExecutable: %v", err)
	}
	if got != java {
		t.Errorf("java = %q, want %q", got, java)
	}
}

// TestJavaIn checks the helper that looks inside a JRE folder.
func TestJavaIn(t *testing.T) {
	home := t.TempDir()
	if got := javaIn(home); got != "" {
		t.Errorf("javaIn(empty) = %q, want no java", got)
	}

	bin := filepath.Join(home, "bin")
	if err := os.MkdirAll(bin, 0o755); err != nil {
		t.Fatal(err)
	}
	java := filepath.Join(bin, "java"+javaSuffix())
	if err := os.WriteFile(java, []byte("#!/bin/sh\n"), 0o755); err != nil {
		t.Fatal(err)
	}

	if got := javaIn(home); got != java {
		t.Errorf("javaIn = %q, want %q", got, java)
	}
}
