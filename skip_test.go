package main

import (
	"go/ast"
	"go/types"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

func TestSkippedFuncsCommon(t *testing.T) {
	expected := make([]string, 0, len(skippedFuncs))
	for key := range skippedFuncs {
		if strings.HasPrefix(key, "syscall.") {
			continue
		}
		expected = append(expected, key)
	}
	sort.Strings(expected)
	checkSkippedSource(t, allSkippedCode, expected)
}

func checkSkippedSource(t *testing.T, src string, expected []string) {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(
		filepath.Join(dir, "go.mod"),
		[]byte("module skiptest\n\ngo 1.26\n"),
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
	if changed {
		t.Errorf("expected source to be unchanged, got:\n%s", out)
	}

	got := callKeys(t, files[0])
	for _, key := range expected {
		if !got[key] {
			t.Errorf("expected skipped func %q to be covered by test source", key)
		}
	}
	for key := range got {
		if !skippedFuncs[key] {
			t.Errorf("call to %q was not skipped", key)
		}
	}
}

func TestEnabledFuncs(t *testing.T) {
	resetEnabledFuncs(t)
	enabledFuncs["strings.SplitN"] = true
	enabledFuncs["fmt.Println"] = true

	src := `package main

import (
	"fmt"
	"strings"
)

func main() {
	strings.SplitN("a", "b", 2)
	fmt.Println(1, 2, 3)
}
`
	got, changed := processInline(t, src)
	if !changed {
		t.Fatal("expected source to change")
	}
	want := `package main

import (
	"fmt"
	"strings"
)

func main() {
	strings.SplitN(
		"a", // s
		"b", // sep
		2,   // n
	)
	fmt.Println(
		1, // a
		2, // a
		3, // a
	)
}
`
	if got != want {
		t.Errorf("unexpected output:\n--- got ---\n%s--- want ---\n%s", got, want)
	}
}

func callKeys(t *testing.T, lf *loadedFile) map[string]bool {
	t.Helper()
	keys := map[string]bool{}
	ast.Inspect(lf.astFile, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok || len(call.Args) < 3 {
			return true
		}
		var obj types.Object
		switch fun := call.Fun.(type) {
		case *ast.Ident:
			obj = lf.info.Uses[fun]
		case *ast.SelectorExpr:
			obj = lf.info.Uses[fun.Sel]
			if obj == nil {
				if sel := lf.info.Selections[fun]; sel != nil {
					obj = sel.Obj()
				}
			}
		}
		switch o := obj.(type) {
		case *types.Builtin:
			keys[o.Name()] = true
		case *types.Func:
			keys[funcKey(o)] = true
		default:
			t.Errorf("call at %v has unresolved function %T", call.Pos(), obj)
		}
		return true
	})
	return keys
}

const allSkippedCode = `package main

import (
	cmp "cmp"
	context "context"
	sql "database/sql"
	errors "errors"
	fmt "fmt"
	ast "go/ast"
	doc "go/doc"
	token "go/token"
	types "go/types"
	template "html/template"
	io "io"
	fs "io/fs"
	log "log"
	slog "log/slog"
	textproto "net/textproto"
	url "net/url"
	os "os"
	exec "os/exec"
	signal "os/signal"
	path "path"
	filepath "path/filepath"
	reflect "reflect"
	pprof "runtime/pprof"
	trace "runtime/trace"
	slices "slices"
	strconv "strconv"
	strings "strings"
	testing "testing"
	fstest "testing/fstest"
	template2 "text/template"
	parse "text/template/parse"
	unicode "unicode"
)

func zv[T any]() T {
	var v T
	return v
}

func main() {
	cmp.Or(1, 2, 3)
	zv[*sql.Conn]().ExecContext(zv[context.Context](), zv[string](), zv[any]())
	zv[*sql.Conn]().QueryContext(zv[context.Context](), zv[string](), zv[any]())
	zv[*sql.Conn]().QueryRowContext(zv[context.Context](), zv[string](), zv[any]())
	zv[*sql.DB]().Exec(zv[string](), zv[any](), zv[any]())
	zv[*sql.DB]().ExecContext(zv[context.Context](), zv[string](), zv[any]())
	zv[*sql.DB]().Query(zv[string](), zv[any](), zv[any]())
	zv[*sql.DB]().QueryContext(zv[context.Context](), zv[string](), zv[any]())
	zv[*sql.DB]().QueryRow(zv[string](), zv[any](), zv[any]())
	zv[*sql.DB]().QueryRowContext(zv[context.Context](), zv[string](), zv[any]())
	zv[*sql.Row]().Scan(zv[any](), zv[any](), zv[any]())
	zv[*sql.Rows]().Scan(zv[any](), zv[any](), zv[any]())
	zv[*sql.Stmt]().Exec(zv[any](), zv[any](), zv[any]())
	zv[*sql.Stmt]().ExecContext(zv[context.Context](), zv[any](), zv[any]())
	zv[*sql.Stmt]().Query(zv[any](), zv[any](), zv[any]())
	zv[*sql.Stmt]().QueryContext(zv[context.Context](), zv[any](), zv[any]())
	zv[*sql.Stmt]().QueryRow(zv[any](), zv[any](), zv[any]())
	zv[*sql.Stmt]().QueryRowContext(zv[context.Context](), zv[any](), zv[any]())
	zv[*sql.Tx]().Exec(zv[string](), zv[any](), zv[any]())
	zv[*sql.Tx]().ExecContext(zv[context.Context](), zv[string](), zv[any]())
	zv[*sql.Tx]().Query(zv[string](), zv[any](), zv[any]())
	zv[*sql.Tx]().QueryContext(zv[context.Context](), zv[string](), zv[any]())
	zv[*sql.Tx]().QueryRow(zv[string](), zv[any](), zv[any]())
	zv[*sql.Tx]().QueryRowContext(zv[context.Context](), zv[string](), zv[any]())
	errors.Join(zv[error](), zv[error](), zv[error]())
	fmt.Append(zv[[]byte](), zv[any](), zv[any]())
	fmt.Appendf(zv[[]byte](), zv[string](), zv[any]())
	fmt.Appendln(zv[[]byte](), zv[any](), zv[any]())
	fmt.Errorf(zv[string](), zv[any](), zv[any]())
	fmt.Fprint(zv[io.Writer](), zv[any](), zv[any]())
	fmt.Fprintf(zv[io.Writer](), zv[string](), zv[any]())
	fmt.Fprintln(zv[io.Writer](), zv[any](), zv[any]())
	fmt.Fscan(zv[io.Reader](), zv[any](), zv[any]())
	fmt.Fscanf(zv[io.Reader](), zv[string](), zv[any]())
	fmt.Fscanln(zv[io.Reader](), zv[any](), zv[any]())
	fmt.Print(zv[any](), zv[any](), zv[any]())
	fmt.Printf(zv[string](), zv[any](), zv[any]())
	fmt.Println(zv[any](), zv[any](), zv[any]())
	fmt.Scan(zv[any](), zv[any](), zv[any]())
	fmt.Scanf(zv[string](), zv[any](), zv[any]())
	fmt.Scanln(zv[any](), zv[any](), zv[any]())
	fmt.Sprint(zv[any](), zv[any](), zv[any]())
	fmt.Sprintf(zv[string](), zv[any](), zv[any]())
	fmt.Sprintln(zv[any](), zv[any](), zv[any]())
	fmt.Sscan(zv[string](), zv[any](), zv[any]())
	fmt.Sscanf(zv[string](), zv[string](), zv[any]())
	fmt.Sscanln(zv[string](), zv[any](), zv[any]())
	doc.Examples(zv[*ast.File](), zv[*ast.File](), zv[*ast.File]())
	doc.NewFromFiles(zv[*token.FileSet](), zv[[]*ast.File](), zv[string]())
	zv[*token.FileSet]().AddExistingFiles(zv[*token.File](), zv[*token.File](), zv[*token.File]())
	types.NewTuple(zv[*types.Var](), zv[*types.Var](), zv[*types.Var]())
	zv[*template.Template]().Option(zv[string](), zv[string](), zv[string]())
	zv[*template.Template]().ParseFS(zv[fs.FS](), zv[string](), zv[string]())
	zv[*template.Template]().ParseFiles(zv[string](), zv[string](), zv[string]())
	template.HTMLEscaper(zv[any](), zv[any](), zv[any]())
	template.JSEscaper(zv[any](), zv[any](), zv[any]())
	template.ParseFS(zv[fs.FS](), zv[string](), zv[string]())
	template.ParseFiles(zv[string](), zv[string](), zv[string]())
	template.URLQueryEscaper(zv[any](), zv[any](), zv[any]())
	io.MultiReader(zv[io.Reader](), zv[io.Reader](), zv[io.Reader]())
	io.MultiWriter(zv[io.Writer](), zv[io.Writer](), zv[io.Writer]())
	zv[*log.Logger]().Fatal(zv[any](), zv[any](), zv[any]())
	zv[*log.Logger]().Fatalf(zv[string](), zv[any](), zv[any]())
	zv[*log.Logger]().Fatalln(zv[any](), zv[any](), zv[any]())
	zv[*log.Logger]().Panic(zv[any](), zv[any](), zv[any]())
	zv[*log.Logger]().Panicf(zv[string](), zv[any](), zv[any]())
	zv[*log.Logger]().Panicln(zv[any](), zv[any](), zv[any]())
	zv[*log.Logger]().Print(zv[any](), zv[any](), zv[any]())
	zv[*log.Logger]().Printf(zv[string](), zv[any](), zv[any]())
	zv[*log.Logger]().Println(zv[any](), zv[any](), zv[any]())
	log.Fatal(zv[any](), zv[any](), zv[any]())
	log.Fatalf(zv[string](), zv[any](), zv[any]())
	log.Fatalln(zv[any](), zv[any](), zv[any]())
	log.Panic(zv[any](), zv[any](), zv[any]())
	log.Panicf(zv[string](), zv[any](), zv[any]())
	log.Panicln(zv[any](), zv[any](), zv[any]())
	log.Print(zv[any](), zv[any](), zv[any]())
	log.Printf(zv[string](), zv[any](), zv[any]())
	log.Println(zv[any](), zv[any](), zv[any]())
	zv[*slog.Logger]().Debug(zv[string](), zv[any](), zv[any]())
	zv[*slog.Logger]().DebugContext(zv[context.Context](), zv[string](), zv[any]())
	zv[*slog.Logger]().Error(zv[string](), zv[any](), zv[any]())
	zv[*slog.Logger]().ErrorContext(zv[context.Context](), zv[string](), zv[any]())
	zv[*slog.Logger]().Info(zv[string](), zv[any](), zv[any]())
	zv[*slog.Logger]().InfoContext(zv[context.Context](), zv[string](), zv[any]())
	zv[*slog.Logger]().Log(zv[context.Context](), zv[slog.Level](), zv[string]())
	zv[*slog.Logger]().LogAttrs(zv[context.Context](), zv[slog.Level](), zv[string]())
	zv[*slog.Logger]().Warn(zv[string](), zv[any](), zv[any]())
	zv[*slog.Logger]().WarnContext(zv[context.Context](), zv[string](), zv[any]())
	zv[*slog.Logger]().With(zv[any](), zv[any](), zv[any]())
	zv[*slog.Record]().Add(zv[any](), zv[any](), zv[any]())
	zv[*slog.Record]().AddAttrs(zv[slog.Attr](), zv[slog.Attr](), zv[slog.Attr]())
	slog.Debug(zv[string](), zv[any](), zv[any]())
	slog.DebugContext(zv[context.Context](), zv[string](), zv[any]())
	slog.Error(zv[string](), zv[any](), zv[any]())
	slog.ErrorContext(zv[context.Context](), zv[string](), zv[any]())
	slog.Group(zv[string](), zv[any](), zv[any]())
	slog.GroupAttrs(zv[string](), zv[slog.Attr](), zv[slog.Attr]())
	slog.GroupValue(zv[slog.Attr](), zv[slog.Attr](), zv[slog.Attr]())
	slog.Info(zv[string](), zv[any](), zv[any]())
	slog.InfoContext(zv[context.Context](), zv[string](), zv[any]())
	slog.Log(zv[context.Context](), zv[slog.Level](), zv[string]())
	slog.LogAttrs(zv[context.Context](), zv[slog.Level](), zv[string]())
	slog.NewMultiHandler(zv[slog.Handler](), zv[slog.Handler](), zv[slog.Handler]())
	slog.Warn(zv[string](), zv[any](), zv[any]())
	slog.WarnContext(zv[context.Context](), zv[string](), zv[any]())
	slog.With(zv[any](), zv[any](), zv[any]())
	_ = make([]int, 1, 2)
	zv[*textproto.Conn]().Cmd(zv[string](), zv[any](), zv[any]())
	zv[*textproto.Writer]().PrintfLine(zv[string](), zv[any](), zv[any]())
	zv[*url.URL]().JoinPath(zv[string](), zv[string](), zv[string]())
	url.JoinPath(zv[string](), zv[string](), zv[string]())
	os.WriteFile(zv[string](), zv[[]byte](), zv[os.FileMode]())
	exec.Command(zv[string](), zv[string](), zv[string]())
	exec.CommandContext(zv[context.Context](), zv[string](), zv[string]())
	signal.Ignore(zv[os.Signal](), zv[os.Signal](), zv[os.Signal]())
	signal.Notify(zv[chan<- os.Signal](), zv[os.Signal](), zv[os.Signal]())
	signal.NotifyContext(zv[context.Context](), zv[os.Signal](), zv[os.Signal]())
	signal.Reset(zv[os.Signal](), zv[os.Signal](), zv[os.Signal]())
	path.Join(zv[string](), zv[string](), zv[string]())
	filepath.Join(zv[string](), zv[string](), zv[string]())
	reflect.Append(zv[reflect.Value](), zv[reflect.Value](), zv[reflect.Value]())
	pprof.Labels(zv[string](), zv[string](), zv[string]())
	trace.Logf(zv[context.Context](), zv[string](), zv[string]())
	slices.Concat([]int{1}, []int{2}, []int{3})
	slices.Insert([]int{}, 0, 1)
	slices.Replace([]int{}, 0, 1, 2)
	strconv.FormatFloat(zv[float64](), zv[byte](), zv[int](), zv[int]())
	strconv.ParseInt(zv[string](), zv[int](), zv[int]())
	strconv.ParseUint(zv[string](), zv[int](), zv[int]())
	strings.NewReplacer(zv[string](), zv[string](), zv[string]())
	strings.ReplaceAll(zv[string](), zv[string](), zv[string]())
	strings.SplitN(zv[string](), zv[string](), zv[int]())
	zv[*testing.T]().Error(zv[any](), zv[any](), zv[any]())
	zv[*testing.T]().Errorf(zv[string](), zv[any](), zv[any]())
	zv[*testing.T]().Fatal(zv[any](), zv[any](), zv[any]())
	zv[*testing.T]().Fatalf(zv[string](), zv[any](), zv[any]())
	zv[*testing.T]().Log(zv[any](), zv[any](), zv[any]())
	zv[*testing.T]().Logf(zv[string](), zv[any](), zv[any]())
	zv[*testing.T]().Skip(zv[any](), zv[any](), zv[any]())
	zv[*testing.T]().Skipf(zv[string](), zv[any](), zv[any]())
	zv[*testing.F]().Add(zv[any](), zv[any](), zv[any]())
	zv[testing.TB]().Error(zv[any](), zv[any](), zv[any]())
	zv[testing.TB]().Errorf(zv[string](), zv[any](), zv[any]())
	zv[testing.TB]().Fatal(zv[any](), zv[any](), zv[any]())
	zv[testing.TB]().Fatalf(zv[string](), zv[any](), zv[any]())
	zv[testing.TB]().Log(zv[any](), zv[any](), zv[any]())
	zv[testing.TB]().Logf(zv[string](), zv[any](), zv[any]())
	zv[testing.TB]().Skip(zv[any](), zv[any](), zv[any]())
	zv[testing.TB]().Skipf(zv[string](), zv[any](), zv[any]())
	fstest.TestFS(zv[fs.FS](), zv[string](), zv[string]())
	zv[*template2.Template]().Option(zv[string](), zv[string](), zv[string]())
	zv[*template2.Template]().ParseFS(zv[fs.FS](), zv[string](), zv[string]())
	zv[*template2.Template]().ParseFiles(zv[string](), zv[string](), zv[string]())
	template2.HTMLEscaper(zv[any](), zv[any](), zv[any]())
	template2.JSEscaper(zv[any](), zv[any](), zv[any]())
	template2.ParseFS(zv[fs.FS](), zv[string](), zv[string]())
	template2.ParseFiles(zv[string](), zv[string](), zv[string]())
	template2.URLQueryEscaper(zv[any](), zv[any](), zv[any]())
	zv[*parse.Tree]().Parse(zv[string](), zv[string](), zv[string](), zv[map[string]*parse.Tree]())
	parse.New(zv[string](), zv[map[string]any](), zv[map[string]any]())
	parse.Parse(zv[string](), zv[string](), zv[string](), zv[string]())
	unicode.In(zv[rune](), zv[*unicode.RangeTable](), zv[*unicode.RangeTable]())
}
`
