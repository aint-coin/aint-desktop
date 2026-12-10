package aint

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
)

// javaExecutable returns the java the nodes are started with.
//
// PATH alone is not enough: when the Windows installer has just installed the
// JRE, the application (started from the finish page) still has the environment
// it was started with, so java is not on ITS path. Look at JAVA_HOME and at the
// folders Java is normally installed in first, and only then at PATH.
func javaExecutable() (string, error) {
	// An explicit path, or the stand-in the tests use.
	if strings.ContainsAny(javaCommand, `/\`) {
		return javaCommand, nil
	}

	if home := os.Getenv("JAVA_HOME"); home != "" {
		if candidate := javaIn(home); candidate != "" {
			return candidate, nil
		}
	}

	for _, pattern := range javaInstallPatterns() {
		matches, err := filepath.Glob(pattern)
		if err != nil {
			continue
		}

		// Highest version last, so walk backwards and take the first that works.
		sort.Sort(sort.StringSlice(matches))
		for i := len(matches) - 1; i >= 0; i-- {
			if info, err := os.Stat(matches[i]); err == nil && !info.IsDir() {
				return matches[i], nil
			}
		}
	}

	if path, err := exec.LookPath(javaCommand); err == nil {
		return path, nil
	}

	return "", fmt.Errorf("no Java runtime found: install one from https://adoptium.net/ or set JAVA_HOME")
}

// javaIn returns the java executable of the JRE installed in dir, or "".
func javaIn(dir string) string {
	candidate := filepath.Join(dir, "bin", "java"+javaSuffix())
	if info, err := os.Stat(candidate); err == nil && !info.IsDir() {
		return candidate
	}
	return ""
}

// javaSuffix is the file name suffix of the java executable.
func javaSuffix() string {
	if runtime.GOOS == "windows" {
		return ".exe"
	}
	return ""
}

// javaInstallPatterns are the places the Java runtime is installed in, as glob
// patterns for its executable.
func javaInstallPatterns() []string {
	suffix := javaSuffix()

	switch runtime.GOOS {
	case "windows":
		var patterns []string
		for _, root := range []string{
			os.Getenv("ProgramFiles"),
			os.Getenv("ProgramFiles(x86)"),
			os.Getenv("LOCALAPPDATA") + `\Programs`,
		} {
			if root == "" {
				continue
			}
			for _, vendor := range [][2]string{
				{"Eclipse Adoptium", "jre-*"},
				{"Eclipse Adoptium", "jdk-*"},
				{"Java", "jre*"},
				{"Java", "jdk*"},
				{"Microsoft", "jdk-*"},
				{"Zulu", "*"},
				{"BellSoft", "LibericaJDK-*"},
			} {
				patterns = append(patterns, filepath.Join(root, vendor[0], vendor[1], "bin", "java"+suffix))
			}
		}
		return patterns

	case "darwin":
		return []string{"/Library/Java/JavaVirtualMachines/*/Contents/Home/bin/java"}

	default:
		return []string{
			"/usr/lib/jvm/*/bin/java",
			"/usr/local/lib/jvm/*/bin/java",
			"/opt/java/*/bin/java",
		}
	}
}
