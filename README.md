# go-arg-comment-lint

A Go tool that finds function calls with 3 or more arguments and rewrites them to a one-argument-per-line format, adding the called function's parameter name as a comment on each argument line.

It uses `github.com/dave/dst` (a decorated/full syntax tree) to preserve existing comments and formatting details that `go/ast` would discard. Parameter names are resolved through `golang.org/x/tools/go/packages` and `go/types`.

## Build

```sh
go build -o go-arg-comment-lint .
```

## Usage

```sh
go-arg-comment-lint [flags] [file.go | package | dir]...
```

With no arguments, it processes the package in the current directory.

Flags:

- `-w` write changes back to the source files instead of printing to stdout.
- `-enable-args-in-value` skip adding a comment when the argument's source text already contains the parameter name (enabled by default; pass `-enable-args-in-value=false` to disable).
- `-enable-func-values` add comments to inline function literal arguments (skipped by default).

Without `-w`, the resulting source is printed to stdout, following `gofmt` convention.

### Examples

Print a transformed file:

```sh
go-arg-comment-lint main.go
```

Rewrite files in place:

```sh
go-arg-comment-lint -w main.go
go-arg-comment-lint -w ./...
```

### Transformation

Before:

```go
func foo(alpha, beta, gamma int) {}

func main() {
	foo(1, 2, 3)
}
```

After:

```go
func foo(alpha, beta, gamma int) {}

func main() {
	foo(
		1, // alpha
		2, // beta
		3, // gamma
	)
}
```

Existing comments are preserved. If an argument already has a comment containing the parameter name, no duplicate comment is added. If an existing comment does not contain the parameter name, the name is appended to the comment on the same line.

## Configuration

A list of parameter names to skip can be read from `.arg-comment-lint.toml` (searched
in the current directory and its parents):

```toml
skip-args = ["ctx", "opts"]
skip-funcs = ["skipFunc", "method", "closure"]
enable-args-in-value = true
enable-func-values = false
enable-funcs = ["strings.SplitN", "os.WriteFile"]
```

`skip-funcs` skips processing calls to functions with the given names. The name may refer to a package-level function, a method, or a variable holding a closure. Qualified names such as `pkg.Func` are also accepted.

`enable-args-in-value` enables skipping the comment when an argument's source text contains the parameter name. It is enabled by default and can be disabled with the `-enable-args-in-value=false` flag.

Inline function literals passed as arguments (`func(...) ... {...}`) are skipped when adding comments by default. Set `enable-func-values = true` or pass `-enable-func-values` to add comments to them.

`enable-funcs` lists functions from the exclusion list below that should be processed instead of skipped. This applies to every function in the exclusion list, including both variadic and non-variadic functions. Use the same names as shown in the list, such as `strings.SplitN` or `os/exec.Command`.

## Exclusions

Calls to the built-in `make` function are left unchanged.

Calls to standard-library variadic functions (`...`) are left unchanged, including logging, printing, formatting, scanning, and similar APIs such as:

- `log/slog.Debug`, `log/slog.Info`, `log/slog.Warn`, `log/slog.Error`, `log/slog.DebugContext`, `log/slog.InfoContext`, `log/slog.WarnContext`, `log/slog.ErrorContext`, `log/slog.Log`, `log/slog.LogAttrs`, and methods on `*log/slog.Logger`
- `log.Print`, `log.Printf`, `log.Println`, `log.Fatal`, `log.Fatalf`, `log.Fatalln`, `log.Panic`, `log.Panicf`, `log.Panicln`, and methods on `*log.Logger`
- `fmt.Print`, `fmt.Printf`, `fmt.Println`, `fmt.Sprint`, `fmt.Sprintf`, `fmt.Sprintln`, `fmt.Fprint`, `fmt.Fprintf`, `fmt.Fprintln`, `fmt.Scan`, `fmt.Scanf`, `fmt.Scanln`, `fmt.Fscan`, `fmt.Fscanf`, `fmt.Fscanln`, `fmt.Sscan`, `fmt.Sscanf`, `fmt.Sscanln`, `fmt.Append`, `fmt.Appendf`, `fmt.Appendln`, `fmt.Errorf`
- other stdlib variadic functions such as `errors.Join`, `slices.Concat`, `path.Join`, `os/exec.Command`, `os/exec.CommandContext`

The complete explicit list is maintained in `skippedFuncs` in `skip.go`.

Non-variadic functions are also skipped by the explicit list, for example:

- `strings.SplitN`
- `strings.ReplaceAll`
- `strconv.ParseUint`
- `strconv.ParseInt`
- `strconv.FormatFloat`
- `os.WriteFile`

All of these can be re-enabled with `enable-funcs`.

Nested calls inside an excluded call are still processed when they themselves have 3 or more arguments.
