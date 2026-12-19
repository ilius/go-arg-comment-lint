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

A list of parameter names to skip can be read from `pyproject.toml` (searched
in the current directory and its parents):

```toml
[tool.go-arg-comment-lint]
ignore-args = ["ctx", "opts"]
```

`skip-args` is accepted as an alias for `ignore-args`.

## Exclusions

Calls to the built-in `make` function are left unchanged.

Calls to standard-library variadic functions (`...`) are left unchanged, including logging, printing, formatting, scanning, and similar APIs such as:

- `log/slog.Debug`, `Info`, `Warn`, `Error` and other variadic stdlib functions
- `log.Print*`, `log.Fatal*`, `log.Panic*`
- `fmt.Print*`, `fmt.Sprint*`, `fmt.Fprint*`, `fmt.Scan*`, `fmt.Errorf`
- other stdlib variadic functions such as `errors.Join`, `slices.Concat`, `path.Join`, `os/exec.Command`

Calls to the following standard-library functions are also left unchanged:

- `strings.SplitN`
- `strings.ReplaceAll`
- `strconv.ParseUint`
- `strconv.ParseInt`
- `strconv.FormatFloat`
- `os.WriteFile`

Nested calls inside an excluded call are still processed when they themselves have 3 or more arguments.
