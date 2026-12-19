package main

import (
	"os"
	"path/filepath"
	"testing"
)

func resetIgnoredArgNames(t *testing.T) {
	t.Helper()
	old := ignoredArgNames
	ignoredArgNames = map[string]bool{}
	t.Cleanup(func() {
		ignoredArgNames = old
	})
}

func resetEnabledFuncs(t *testing.T) {
	t.Helper()
	old := enabledFuncs
	enabledFuncs = map[string]bool{}
	t.Cleanup(func() {
		enabledFuncs = old
	})
}

func resetSkippedArgFuncs(t *testing.T) {
	t.Helper()
	old := skippedArgFuncs
	skippedArgFuncs = map[string]bool{}
	t.Cleanup(func() {
		skippedArgFuncs = old
	})
}

func resetEnableArgsInValue(t *testing.T) {
	t.Helper()
	old := enableArgsInValue
	enableArgsInValue = false
	t.Cleanup(func() {
		enableArgsInValue = old
	})
}

func TestLoadIgnoredArgNames(t *testing.T) {
	t.Run("keys", func(t *testing.T) {
		resetIgnoredArgNames(t)
		dir := t.TempDir()
		if err := os.WriteFile(
			filepath.Join(dir, ".arg-comment-lint.toml"),
			[]byte(`skip-args = ["ctx", ""]
skip_args = ["opts"]
`),
			0o644,
		); err != nil {
			t.Fatal(err)
		}
		t.Chdir(dir)
		if err := loadIgnoredArgNames(); err != nil {
			t.Fatal(err)
		}
		for _, name := range []string{"ctx", "opts"} {
			if !ignoredArgNames[name] {
				t.Errorf("expected %q to be ignored", name)
			}
		}
		if len(ignoredArgNames) != 2 {
			t.Errorf("expected 2 ignored names, got %v", ignoredArgNames)
		}
	})

	t.Run("parent directory", func(t *testing.T) {
		resetIgnoredArgNames(t)
		root := t.TempDir()
		if err := os.WriteFile(
			filepath.Join(root, ".arg-comment-lint.toml"),
			[]byte(`skip-args = ["parent"]
`),
			0o644,
		); err != nil {
			t.Fatal(err)
		}
		child := filepath.Join(root, "a", "b")
		if err := os.MkdirAll(child, 0o755); err != nil {
			t.Fatal(err)
		}
		t.Chdir(child)
		if err := loadIgnoredArgNames(); err != nil {
			t.Fatal(err)
		}
		if !ignoredArgNames["parent"] {
			t.Errorf("expected parent skip-args to be loaded, got %v", ignoredArgNames)
		}
	})

	t.Run("unrelated keys", func(t *testing.T) {
		resetIgnoredArgNames(t)
		dir := t.TempDir()
		if err := os.WriteFile(
			filepath.Join(dir, ".arg-comment-lint.toml"),
			[]byte("[project]\nname = \"test\"\n"),
			0o644,
		); err != nil {
			t.Fatal(err)
		}
		t.Chdir(dir)
		if err := loadIgnoredArgNames(); err != nil {
			t.Fatal(err)
		}
		if len(ignoredArgNames) != 0 {
			t.Errorf("expected no ignored names, got %v", ignoredArgNames)
		}
	})

	t.Run("invalid toml", func(t *testing.T) {
		resetIgnoredArgNames(t)
		dir := t.TempDir()
		if err := os.WriteFile(
			filepath.Join(dir, ".arg-comment-lint.toml"),
			[]byte("[\nskip-args = [\"ctx\"]\n"),
			0o644,
		); err != nil {
			t.Fatal(err)
		}
		t.Chdir(dir)
		if err := loadIgnoredArgNames(); err == nil {
			t.Fatal("expected error for invalid TOML")
		}
	})

	t.Run("skip funcs", func(t *testing.T) {
		resetSkippedArgFuncs(t)
		dir := t.TempDir()
		if err := os.WriteFile(
			filepath.Join(dir, ".arg-comment-lint.toml"),
			[]byte(`skip-funcs = ["foo", ""]
skip_funcs = ["bar"]
`),
			0o644,
		); err != nil {
			t.Fatal(err)
		}
		t.Chdir(dir)
		if err := loadIgnoredArgNames(); err != nil {
			t.Fatal(err)
		}
		for _, name := range []string{"foo", "bar"} {
			if !skippedArgFuncs[name] {
				t.Errorf("expected %q to be skipped", name)
			}
		}
		if len(skippedArgFuncs) != 2 {
			t.Errorf("expected 2 skipped funcs, got %v", skippedArgFuncs)
		}
	})

	t.Run("enable args in value", func(t *testing.T) {
		resetIgnoredArgNames(t)
		resetEnableArgsInValue(t)
		resetEnabledFuncs(t)
		dir := t.TempDir()
		if err := os.WriteFile(
			filepath.Join(dir, ".arg-comment-lint.toml"),
			[]byte(`enable-args-in-value = true
enable-funcs = ["strings.SplitN", ""]
`),
			0o644,
		); err != nil {
			t.Fatal(err)
		}
		t.Chdir(dir)
		if err := loadIgnoredArgNames(); err != nil {
			t.Fatal(err)
		}
		if !enableArgsInValue {
			t.Error("expected enableArgsInValue to be true")
		}
		if !enabledFuncs["strings.SplitN"] {
			t.Errorf("expected strings.SplitN to be enabled, got %v", enabledFuncs)
		}
		if len(enabledFuncs) != 1 {
			t.Errorf("expected 1 enabled func, got %v", enabledFuncs)
		}
	})
}
