package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestCLI(t *testing.T) {
	bin := filepath.Join(t.TempDir(), "go-arg-comment-lint")
	build := exec.Command("go", "build", "-o", bin, ".")
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build failed: %v\n%s", err, out)
	}

	const src = `package main

func foo(alpha, beta, gamma int) {}

func main() {
	foo(1, 2, 3)
}
`
	const want = `package main

func foo(alpha, beta, gamma int) {}

func main() {
	foo(
		1, // alpha
		2, // beta
		3, // gamma
	)
}
`

	setupDir := func(t *testing.T) string {
		t.Helper()
		dir := t.TempDir()
		if err := os.WriteFile(
			filepath.Join(dir, "go.mod"),
			[]byte("module clitest\n\ngo 1.26\n"),
			0o644,
		); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "main.go"), []byte(src), 0o644); err != nil {
			t.Fatal(err)
		}
		return dir
	}

	t.Run("stdout", func(t *testing.T) {
		dir := setupDir(t)
		cmd := exec.Command(bin, "main.go")
		cmd.Dir = dir
		out, err := cmd.Output()
		if err != nil {
			t.Fatalf("run failed: %v", err)
		}
		if string(out) != want {
			t.Errorf("unexpected output:\n--- got ---\n%s--- want ---\n%s", out, want)
		}
		got, err := os.ReadFile(filepath.Join(dir, "main.go"))
		if err != nil {
			t.Fatal(err)
		}
		if string(got) != src {
			t.Errorf("source file was modified without -w:\n%s", got)
		}
	})

	t.Run("write", func(t *testing.T) {
		dir := setupDir(t)
		path := filepath.Join(dir, "main.go")
		cmd := exec.Command(bin, "-w", "main.go")
		cmd.Dir = dir
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("run failed: %v\n%s", err, out)
		}
		got, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if string(got) != want {
			t.Errorf("unexpected rewritten file:\n--- got ---\n%s--- want ---\n%s", got, want)
		}

		cmd = exec.Command(bin, "-w", "main.go")
		cmd.Dir = dir
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("second run failed: %v\n%s", err, out)
		}
		got, err = os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if string(got) != want {
			t.Errorf("unexpected file after second run:\n%s", got)
		}
	})

	t.Run("default directory", func(t *testing.T) {
		dir := setupDir(t)
		cmd := exec.Command(bin)
		cmd.Dir = dir
		out, err := cmd.Output()
		if err != nil {
			t.Fatalf("run failed: %v", err)
		}
		if string(out) != want {
			t.Errorf("unexpected output:\n--- got ---\n%s--- want ---\n%s", out, want)
		}
	})
}
