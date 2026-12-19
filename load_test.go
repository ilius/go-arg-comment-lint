package main

import (
	"os"
	"path/filepath"
	"sort"
	"testing"
)

func writeTestFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestLoadFiles(t *testing.T) {
	dir := t.TempDir()
	dir, err := filepath.EvalSymlinks(dir)
	if err != nil {
		t.Fatal(err)
	}
	writeTestFile(t, filepath.Join(dir, "go.mod"), "module loadtest\n\ngo 1.26\n")
	aPath := filepath.Join(dir, "a.go")
	bPath := filepath.Join(dir, "b.go")
	testPath := filepath.Join(dir, "b_test.go")
	cPath := filepath.Join(dir, "sub", "c.go")
	writeTestFile(t, aPath, "package loadtest\n\nfunc A() {}\n")
	writeTestFile(t, bPath, "package loadtest\n\nfunc B() {}\n")
	writeTestFile(t, testPath, "package loadtest\n\nimport \"testing\"\n\nfunc TestB(t *testing.T) {}\n")
	writeTestFile(t, cPath, "package sub\n\nfunc C() {}\n")
	t.Chdir(dir)

	paths := func(files []*loadedFile) []string {
		result := make([]string, len(files))
		for i, lf := range files {
			result[i] = lf.path
		}
		return result
	}

	t.Run("explicit file", func(t *testing.T) {
		files, err := loadFiles([]string{"b.go"})
		if err != nil {
			t.Fatal(err)
		}
		got := paths(files)
		if len(got) != 1 || got[0] != bPath {
			t.Fatalf("unexpected files: %v", got)
		}
		if files[0].astFile == nil || files[0].info == nil || files[0].fset == nil {
			t.Errorf("expected loaded package data for %s", bPath)
		}
	})

	t.Run("multiple explicit files sorted and deduplicated", func(t *testing.T) {
		files, err := loadFiles([]string{"b.go", "a.go", "a.go"})
		if err != nil {
			t.Fatal(err)
		}
		got := paths(files)
		want := []string{aPath, bPath}
		if len(got) != len(want) || got[0] != want[0] || got[1] != want[1] {
			t.Fatalf("unexpected files: %v, want %v", got, want)
		}
	})

	t.Run("directory", func(t *testing.T) {
		files, err := loadFiles([]string{"."})
		if err != nil {
			t.Fatal(err)
		}
		got := paths(files)
		want := []string{aPath, bPath, testPath}
		sort.Strings(want)
		if !equalStrings(got, want) {
			t.Errorf("unexpected files: %v, want %v", got, want)
		}
	})

	t.Run("recursive pattern", func(t *testing.T) {
		files, err := loadFiles([]string{"./..."})
		if err != nil {
			t.Fatal(err)
		}
		got := paths(files)
		want := []string{aPath, bPath, testPath, cPath}
		sort.Strings(want)
		if !equalStrings(got, want) {
			t.Errorf("unexpected files: %v, want %v", got, want)
		}
	})

	t.Run("package pattern", func(t *testing.T) {
		files, err := loadFiles([]string{"loadtest/sub"})
		if err != nil {
			t.Fatal(err)
		}
		got := paths(files)
		if len(got) != 1 || got[0] != cPath {
			t.Fatalf("unexpected files: %v", got)
		}
	})
}

func equalStrings(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func TestSortedKeys(t *testing.T) {
	got := sortedKeys(map[string]bool{"b": true, "a": true, "c": true})
	want := []string{"a", "b", "c"}
	if !equalStrings(got, want) {
		t.Errorf("unexpected keys: %v, want %v", got, want)
	}
}
