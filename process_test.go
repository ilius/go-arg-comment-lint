package main

import (
	"os"
	"path/filepath"
	"testing"
)

func processInline(t *testing.T, src string) (string, bool) {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(
		filepath.Join(dir, "go.mod"),
		[]byte("module processtest\n\ngo 1.26\n"),
		0o644,
	); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "main.go")
	if err := os.WriteFile(path, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Chdir(dir)

	files, err := loadFiles([]string{path})
	if err != nil {
		t.Fatal(err)
	}
	if len(files) != 1 {
		t.Fatalf("expected 1 file, got %d", len(files))
	}
	out, changed, err := processFile(files[0])
	if err != nil {
		t.Fatal(err)
	}
	return string(out), changed
}

func TestProcessFile(t *testing.T) {
	tests := []struct {
		name    string
		src     string
		want    string
		changed bool
	}{
		{
			name:    "basic",
			changed: true,
			src: `package main

func foo(alpha, beta, gamma int) {}

func main() {
	foo(1, 2, 3)
}
`,
			want: `package main

func foo(alpha, beta, gamma int) {}

func main() {
	foo(
		1, // alpha
		2, // beta
		3, // gamma
	)
}
`,
		},
		{
			name: "fewer than three args",
			src: `package main

func foo(alpha, beta int) {}

func main() {
	foo(1, 2)
	foo()
}
`,
			want: `package main

func foo(alpha, beta int) {}

func main() {
	foo(1, 2)
	foo()
}
`,
		},
		{
			name:    "variadic and unnamed args",
			changed: true,
			src: `package main

func vf(first int, rest ...int) {}

func unnamed(int, int, int) {}

func blank(_ int, _ int, _ int) {}

func main() {
	vf(1, 2, 3)
	unnamed(1, 2, 3)
	blank(1, 2, 3)
}
`,
			want: `package main

func vf(first int, rest ...int) {}

func unnamed(int, int, int) {}

func blank(_ int, _ int, _ int) {}

func main() {
	vf(
		1, // first
		2, // rest
		3, // rest
	)
	unnamed(1, 2, 3)
	blank(1, 2, 3)
}
`,
		},
		{
			name:    "arg source contains param name",
			changed: true,
			src: `package main

func bar(maxCount, fooName, other int) {}

func getMaxCount() int { return 1 }

func getFooName() int { return 2 }

func main() {
	bar(maxCount, 2, 3)
	bar(getMaxCount(), getFooName(), 3)
	bar(1, "fooName", 3)
}
`,
			want: `package main

func bar(maxCount, fooName, other int) {}

func getMaxCount() int { return 1 }

func getFooName() int { return 2 }

func main() {
	bar(
		maxCount,
		2, // fooName
		3, // other
	)
	bar(
		getMaxCount(),
		getFooName(),
		3, // other
	)
	bar(
		1, // maxCount
		"fooName",
		3, // other
	)
}
`,
		},
		{
			name:    "existing comments",
			changed: true,
			src: `package main

func foo(alpha, beta, gamma int) {}

func main() {
	foo(
		6, // first
		7,
		8,
	)
	foo(
		10, // alpha
		11,
		12,
	)
	foo(
		13 /* beta */, 14,
		15,
	)
	foo(
		16,
		// comment above beta
		17,
		18,
	)
	foo(
		19, // comment before beta
		20,
		21,
	)
}
`,
			want: `package main

func foo(alpha, beta, gamma int) {}

func main() {
	foo(
		6, // first // alpha
		7, // beta
		8, // gamma
	)
	foo(
		10, // alpha
		11, // beta
		12, // gamma
	)
	foo(
		13, /* beta */ // alpha
		14, // beta
		15, // gamma
	)
	foo(
		16, // alpha
		// comment above beta
		17,
		18, // gamma
	)
	foo(
		19, // comment before beta // alpha
		20, // beta
		21, // gamma
	)
}
`,
		},
		{
			name:    "mixed case existing comment",
			changed: true,
			src: `package main

func mixed(MaxLen, other, third int) {}

func main() {
	mixed(
		1, // maxlen
		2,
		3,
	)
}
`,
			want: `package main

func mixed(MaxLen, other, third int) {}

func main() {
	mixed(
		1, // maxlen
		2, // other
		3, // third
	)
}
`,
		},
		{
			name:    "nested call inside skipped call",
			changed: true,
			src: `package main

import "fmt"

func foo(alpha, beta, gamma int) {}

func main() {
	fmt.Println("x", foo(1, 2, 3), 4)
}
`,
			want: `package main

import "fmt"

func foo(alpha, beta, gamma int) {}

func main() {
	fmt.Println("x", foo(
		1, // alpha
		2, // beta
		3, // gamma
	), 4)
}
`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, changed := processInline(t, tt.src)
			if changed != tt.changed {
				t.Errorf("changed = %v, want %v", changed, tt.changed)
			}
			if got != tt.want {
				t.Errorf("unexpected output:\n--- got ---\n%s--- want ---\n%s", got, tt.want)
			}
		})
	}
}

func TestProcessFileArgsInValue(t *testing.T) {
	old := enableArgsInValue
	enableArgsInValue = true
	t.Cleanup(func() {
		enableArgsInValue = old
	})

	got, changed := processInline(t, `package main

func bar(maxCount, fooName, other int) {}

func getMaxCount() int { return 1 }

func getFooName() int { return 2 }

func main() {
	bar(maxCount, 2, 3)
	bar(getMaxCount(), getFooName(), 3)
	bar(1, "fooName", 3)
}
`)
	if !changed {
		t.Fatal("expected source to change")
	}
	want := `package main

func bar(maxCount, fooName, other int) {}

func getMaxCount() int { return 1 }

func getFooName() int { return 2 }

func main() {
	bar(
		maxCount,
		2, // fooName
		3, // other
	)
	bar(
		getMaxCount(),
		getFooName(),
		3, // other
	)
	bar(
		1, // maxCount
		"fooName",
		3, // other
	)
}
`
	if got != want {
		t.Errorf("unexpected output:\n--- got ---\n%s--- want ---\n%s", got, want)
	}
}

func TestProcessFileIgnoredArgNames(t *testing.T) {
	resetIgnoredArgNames(t)
	ignoredArgNames["ctx"] = true

	t.Run("one ignored", func(t *testing.T) {
		got, changed := processInline(t, `package main

func foo(ctx, beta, gamma int) {}

func main() {
	foo(1, 2, 3)
}
`)
		if !changed {
			t.Fatal("expected source to change")
		}
		want := `package main

func foo(ctx, beta, gamma int) {}

func main() {
	foo(
		1,
		2, // beta
		3, // gamma
	)
}
`
		if got != want {
			t.Errorf("unexpected output:\n--- got ---\n%s--- want ---\n%s", got, want)
		}
	})

	t.Run("all ignored", func(t *testing.T) {
		ignoredArgNames["beta"] = true
		ignoredArgNames["gamma"] = true
		src := `package main

func foo(ctx, beta, gamma int) {}

func main() {
	foo(1, 2, 3)
}
`
		got, changed := processInline(t, src)
		if changed {
			t.Errorf("expected source to be unchanged, got:\n%s", got)
		}
	})
}

func TestProcessFileUnchanged(t *testing.T) {
	t.Run("all args contain param names", func(t *testing.T) {
		old := enableArgsInValue
		enableArgsInValue = true
		t.Cleanup(func() {
			enableArgsInValue = old
		})
		src := `package main

func bar(maxCount, fooName, other int) {}

func main() {
	bar(
		maxCount,
		fooName,
		other,
	)
}
`
		got, changed := processInline(t, src)
		if changed {
			t.Errorf("expected source to be unchanged, got:\n%s", got)
		}
	})

	t.Run("no calls with three args", func(t *testing.T) {
		src := `package main

func foo(alpha, beta int) {}

func main() {
	foo(1, 2)
}
`
		got, changed := processInline(t, src)
		if changed {
			t.Errorf("expected source to be unchanged, got:\n%s", got)
		}
	})
}

func TestProcessFileMissingPackage(t *testing.T) {
	path := filepath.Join(t.TempDir(), "main.go")
	if err := os.WriteFile(path, []byte("package main\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	out, changed, err := processFile(&loadedFile{path: path})
	if err == nil {
		t.Fatal("expected error for missing package")
	}
	if changed {
		t.Error("expected changed to be false")
	}
	if string(out) != "package main\n" {
		t.Errorf("unexpected source returned: %q", out)
	}
}

func TestProcessFileSkippedArgFuncs(t *testing.T) {
	resetSkippedArgFuncs(t)
	skippedArgFuncs["skipFunc"] = true
	skippedArgFuncs["method"] = true
	skippedArgFuncs["closure"] = true

	src := `package main

type T struct{}

func (T) method(a, b, c int) {}

func skipFunc(a, b, c int) {}

func main() {
	skipFunc(1, 2, 3)
	var t T
	t.method(1, 2, 3)
	closure := func(a, b, c int) {}
	closure(1, 2, 3)
}
`
	got, changed := processInline(t, src)
	if changed {
		t.Errorf("expected source to be unchanged, got:\n%s", got)
	}
}

func TestProcessFileInlineFuncValues(t *testing.T) {
	src := `package main

func foo(callback func(int), alpha, beta int) {}

func main() {
	foo(
		func(x int) {},
		2,
		3,
	)
}
`
	old := enableFuncValues
	enableFuncValues = false
	t.Cleanup(func() {
		enableFuncValues = old
	})

	got, changed := processInline(t, src)
	if !changed {
		t.Fatal("expected source to change")
	}
	want := `package main

func foo(callback func(int), alpha, beta int) {}

func main() {
	foo(
		func(x int) {},
		2, // alpha
		3, // beta
	)
}
`
	if got != want {
		t.Errorf("unexpected output:\n--- got ---\n%s--- want ---\n%s", got, want)
	}

	enableFuncValues = true
	got, changed = processInline(t, src)
	if !changed {
		t.Fatal("expected source to change")
	}
	want = `package main

func foo(callback func(int), alpha, beta int) {}

func main() {
	foo(
		func(x int) {}, // callback
		2,              // alpha
		3,              // beta
	)
}
`
	if got != want {
		t.Errorf("unexpected output with enableFuncValues:\n--- got ---\n%s--- want ---\n%s", got, want)
	}
}
