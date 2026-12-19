package main

import (
	"bytes"
	"flag"
	"fmt"
	"go/ast"
	"go/build"
	"go/token"
	"go/types"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"unicode"

	"github.com/BurntSushi/toml"
	"github.com/dave/dst"
	"github.com/dave/dst/decorator"
	"golang.org/x/tools/go/packages"
)

var ignoredArgNames = map[string]bool{}

type pyprojectConfig struct {
	Tool struct {
		GoArgCommentLint struct {
			IgnoreArgs  []string `toml:"ignore-args"`
			SkipArgs    []string `toml:"skip-args"`
			IgnoreArgs2 []string `toml:"ignore_args"`
			SkipArgs2   []string `toml:"skip_args"`
		} `toml:"go-arg-comment-lint"`
	} `toml:"tool"`
}

func loadIgnoredArgNames() error {
	dir, err := os.Getwd()
	if err != nil {
		return err
	}
	for {
		path := filepath.Join(dir, "pyproject.toml")
		if _, err := os.Stat(path); err == nil {
			var cfg pyprojectConfig
			if _, err := toml.DecodeFile(path, &cfg); err != nil {
				return err
			}
			c := cfg.Tool.GoArgCommentLint
			for _, names := range [][]string{c.IgnoreArgs, c.SkipArgs, c.IgnoreArgs2, c.SkipArgs2} {
				for _, name := range names {
					if name != "" {
						ignoredArgNames[name] = true
					}
				}
			}
			return nil
		} else if !os.IsNotExist(err) {
			return err
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return nil
		}
		dir = parent
	}
}

type loadedFile struct {
	path    string
	fset    *token.FileSet
	astFile *ast.File
	info    *types.Info
}

func main() {
	write := flag.Bool(
		"w",   // name
		false, // value
		"write result back to source file instead of printing to stdout", // usage
	)
	flag.Usage = func() {
		fmt.Fprintf(flag.CommandLine.Output(), "Usage: %s [flags] [file.go | package | dir]...\n", os.Args[0])
		flag.PrintDefaults()
	}
	flag.Parse()

	if err := loadIgnoredArgNames(); err != nil {
		fmt.Fprintf(os.Stderr, "%s: %v\n", os.Args[0], err)
		os.Exit(1)
	}

	args := flag.Args()
	if len(args) == 0 {
		args = []string{"."}
	}

	files, err := loadFiles(args)
	if err != nil {
		fmt.Fprintf(os.Stderr, "%s: %v\n", os.Args[0], err)
		os.Exit(1)
	}

	for _, lf := range files {
		out, changed, err := processFile(lf)
		if err != nil {
			fmt.Fprintf(os.Stderr, "%s: %v\n", lf.path, err)
			os.Exit(1)
		}
		if *write {
			if !changed {
				continue
			}
			mode := os.FileMode(0o644)
			if fi, err := os.Stat(lf.path); err == nil {
				mode = fi.Mode().Perm()
			}
			if err := os.WriteFile(
				lf.path, // name
				out,     // data
				mode,    // perm
			); err != nil {
				fmt.Fprintf(os.Stderr, "%s: %v\n", lf.path, err)
				os.Exit(1)
			}
		} else {
			os.Stdout.Write(out)
		}
	}
}

func loadFiles(args []string) ([]*loadedFile, error) {
	cfg := &packages.Config{
		Mode: packages.NeedName |
			packages.NeedFiles |
			packages.NeedCompiledGoFiles |
			packages.NeedSyntax |
			packages.NeedTypes |
			packages.NeedTypesInfo |
			packages.NeedImports |
			packages.NeedDeps,
		Tests: true,
	}

	var patterns []string
	explicit := map[string]bool{}
	hasPattern := false
	cwd, _ := os.Getwd()

	for _, arg := range args {
		expanded := arg
		if strings.HasSuffix(arg, "/...") {
			patterns = append(patterns, arg)
			hasPattern = true
			continue
		}
		fi, err := os.Stat(arg)
		if err == nil && !fi.IsDir() && strings.HasSuffix(arg, ".go") {
			abs, err := filepath.Abs(arg)
			if err != nil {
				return nil, err
			}
			explicit[abs] = true
			patterns = append(patterns, "file="+abs)
		} else if err == nil && fi.IsDir() {
			abs, err := filepath.Abs(arg)
			if err != nil {
				return nil, err
			}
			rel, err := filepath.Rel(cwd, abs)
			if err == nil && !strings.HasPrefix(rel, "..") {
				if rel == "." {
					patterns = append(patterns, ".")
				} else {
					patterns = append(patterns, "./"+filepath.ToSlash(rel))
				}
			} else {
				patterns = append(patterns, filepath.ToSlash(abs))
			}
			hasPattern = true
		} else {
			patterns = append(patterns, expanded)
			hasPattern = true
		}
	}

	pkgs, err := packages.Load(cfg, patterns...)
	if err != nil {
		return nil, err
	}

	seen := map[string]*loadedFile{}
	for _, pkg := range pkgs {
		for _, pkgErr := range pkg.Errors {
			if pkgErr.Kind == packages.TypeError || pkgErr.Kind == packages.ParseError {
				continue
			}
			fmt.Fprintln(os.Stderr, pkgErr)
		}
		for _, af := range pkg.Syntax {
			tokFile := pkg.Fset.File(af.Pos())
			if tokFile == nil {
				continue
			}
			name := tokFile.Name()
			abs, err := filepath.Abs(name)
			if err != nil {
				abs = name
			}
			if _, ok := seen[abs]; ok {
				continue
			}
			seen[abs] = &loadedFile{
				path:    abs,
				fset:    pkg.Fset,
				astFile: af,
				info:    pkg.TypesInfo,
			}
		}
	}

	var result []*loadedFile
	for path, lf := range seen {
		if !hasPattern && len(explicit) > 0 && !explicit[path] {
			continue
		}
		result = append(result, lf)
	}
	sort.Slice(result, func(i, j int) bool { return result[i].path < result[j].path })

	for _, path := range sortedKeys(explicit) {
		if _, ok := seen[path]; !ok {
			result = append(result, &loadedFile{path: path})
		}
	}
	sort.Slice(result, func(i, j int) bool { return result[i].path < result[j].path })
	return result, nil
}

func sortedKeys(m map[string]bool) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

func processFile(lf *loadedFile) ([]byte, bool, error) {
	src, err := os.ReadFile(lf.path)
	if err != nil {
		return nil, false, err
	}
	if lf.astFile == nil {
		return src, false, fmt.Errorf("could not load Go package for file")
	}

	dstFile, err := decorator.NewDecorator(lf.fset).DecorateFile(lf.astFile)
	if err != nil {
		return nil, false, err
	}

	var astCalls []*ast.CallExpr
	ast.Inspect(lf.astFile, func(n ast.Node) bool {
		if call, ok := n.(*ast.CallExpr); ok {
			astCalls = append(astCalls, call)
		}
		return true
	})

	var dstCalls []*dst.CallExpr
	dst.Inspect(dstFile, func(n dst.Node) bool {
		if call, ok := n.(*dst.CallExpr); ok {
			dstCalls = append(dstCalls, call)
		}
		return true
	})

	var comments []sourceComment
	for _, cg := range lf.astFile.Comments {
		for _, c := range cg.List {
			pos := lf.fset.Position(c.Pos())
			comments = append(comments, sourceComment{
				start: pos.Offset,
				end:   lf.fset.Position(c.End()).Offset,
				line:  pos.Line,
				text:  c.Text,
			})
		}
	}

	matched := len(astCalls) == len(dstCalls)
	for i, call := range dstCalls {
		if len(call.Args) < 3 {
			continue
		}
		if matched && shouldSkipCall(lf.info, astCalls[i]) {
			continue
		}
		var names, argTexts []string
		if matched {
			names = argNames(
				lf.info,
				astCalls[i],
				len(call.Args), // nargs
			)
			argTexts = argSources(astCalls[i], lf.fset, src)
			reassociateComments(call, astCalls[i], lf.fset, src, comments)
		}
		rewriteCall(call, names, argTexts)
	}

	var buf bytes.Buffer
	if err := decorator.Fprint(&buf, dstFile); err != nil {
		return nil, false, err
	}
	out := buf.Bytes()
	return out, !bytes.Equal(src, out), nil
}

func shouldSkipCall(info *types.Info, call *ast.CallExpr) bool {
	if info == nil {
		return false
	}
	var obj types.Object
	switch fun := call.Fun.(type) {
	case *ast.Ident:
		obj = info.Uses[fun]
	case *ast.SelectorExpr:
		obj = info.Uses[fun.Sel]
		if obj == nil {
			if sel := info.Selections[fun]; sel != nil {
				obj = sel.Obj()
			}
		}
	default:
		return false
	}
	if builtin, ok := obj.(*types.Builtin); ok {
		return builtin.Name() == "make"
	}
	fn, ok := obj.(*types.Func)
	if !ok || fn.Pkg() == nil {
		return false
	}
	if skippedFuncs[fn.Pkg().Path()+"."+fn.Name()] {
		return true
	}
	sig, ok := fn.Type().(*types.Signature)
	return ok && sig.Variadic() && isStdlib(fn.Pkg().Path())
}

var skippedFuncs = map[string]bool{
	"strings.SplitN":      true,
	"strings.ReplaceAll":  true,
	"strconv.ParseUint":   true,
	"strconv.ParseInt":    true,
	"strconv.FormatFloat": true,
	"os.WriteFile":        true,
}

var stdlibCache = map[string]bool{}

func isStdlib(path string) bool {
	if v, ok := stdlibCache[path]; ok {
		return v
	}
	pkg, err := build.Default.Import(
		path,
		"",             // srcDir
		build.FindOnly, // mode
	)
	is := err == nil && pkg.Goroot
	stdlibCache[path] = is
	return is
}

func argNames(info *types.Info, call *ast.CallExpr, nargs int) []string {
	names := make([]string, nargs)
	if info == nil {
		return names
	}
	sig, ok := info.TypeOf(call.Fun).(*types.Signature)
	if !ok || sig == nil || sig.Params() == nil {
		return names
	}
	params := sig.Params()
	fixed := params.Len()
	variadic := sig.Variadic()
	for i := 0; i < nargs; i++ {
		idx := i
		if variadic && fixed > 0 && i >= fixed-1 {
			idx = fixed - 1
		}
		if idx < 0 || idx >= fixed {
			continue
		}
		name := params.At(idx).Name()
		if name == "" || name == "_" {
			continue
		}
		names[i] = name
	}
	return names
}

func argSources(call *ast.CallExpr, fset *token.FileSet, src []byte) []string {
	texts := make([]string, len(call.Args))
	for i, arg := range call.Args {
		start := fset.Position(arg.Pos()).Offset
		end := fset.Position(arg.End()).Offset
		if start < 0 || end < 0 || start > len(src) || end > len(src) || start > end {
			continue
		}
		texts[i] = string(src[start:end])
	}
	return texts
}

type sourceComment struct {
	start int
	end   int
	line  int
	text  string
}

func reassociateComments(call *dst.CallExpr, astCall *ast.CallExpr, fset *token.FileSet, src []byte, comments []sourceComment) {
	if len(call.Args) != len(astCall.Args) {
		return
	}
	for i := 1; i < len(astCall.Args); i++ {
		prevEnd := fset.Position(astCall.Args[i-1].End()).Offset
		currPos := fset.Position(astCall.Args[i].Pos())
		currStart := currPos.Offset
		if prevEnd < 0 || currStart < 0 || prevEnd > len(src) || currStart > len(src) || prevEnd > currStart {
			continue
		}
		comma := findComma(
			src,
			prevEnd,   // start
			currStart, // end
		)
		if comma < 0 {
			continue
		}
		for _, c := range comments {
			if c.start <= comma || c.start < prevEnd || c.end > currStart {
				continue
			}
			if c.line != currPos.Line {
				continue
			}
			prevDecs := call.Args[i-1].Decorations()
			currDecs := call.Args[i].Decorations()
			if removeDecoration(&prevDecs.End, c.text) {
				currDecs.Start.Prepend(c.text)
			}
		}
	}
}

func findComma(src []byte, start, end int) int {
	for i := start; i < end; i++ {
		if src[i] == '/' && i+1 < end && src[i+1] == '/' {
			i += 2
			for i < end && src[i] != '\n' {
				i++
			}
			continue
		}
		if src[i] == '/' && i+1 < end && src[i+1] == '*' {
			i += 2
			for i+1 < end && !(src[i] == '*' && src[i+1] == '/') {
				i++
			}
			i++
			continue
		}
		if src[i] == ',' {
			return i
		}
	}
	return -1
}

func removeDecoration(decs *dst.Decorations, text string) bool {
	for i, d := range *decs {
		if d == text {
			*decs = append((*decs)[:i], (*decs)[i+1:]...)
			return true
		}
	}
	return false
}

func rewriteCall(call *dst.CallExpr, names, argTexts []string) {
	needComment := make([]bool, len(call.Args))
	anyComment := false
	for i := range call.Args {
		if i >= len(names) || names[i] == "" {
			continue
		}
		name := names[i]
		if ignoredArgNames[name] {
			continue
		}
		if i < len(argTexts) && strings.Contains(strings.ToLower(argTexts[i]), strings.ToLower(name)) {
			continue
		}
		if hasArgName(call.Args[i].Decorations(), name) {
			continue
		}
		needComment[i] = true
		anyComment = true
	}
	if !anyComment {
		return
	}
	for i, arg := range call.Args {
		decs := arg.Decorations()
		if decs.Before == dst.None {
			decs.Before = dst.NewLine
		}
		if decs.After == dst.None {
			decs.After = dst.NewLine
		}
		if needComment[i] {
			addArgComment(decs, names[i])
		}
	}
}

func hasArgName(decs *dst.NodeDecs, name string) bool {
	for _, d := range decs.Start {
		if containsIdent(d, name) {
			return true
		}
	}
	for _, d := range decs.End {
		if containsIdent(d, name) {
			return true
		}
	}
	return false
}

func addArgComment(decs *dst.NodeDecs, name string) {
	for i := len(decs.End) - 1; i >= 0; i-- {
		if strings.HasPrefix(decs.End[i], "//") {
			decs.End[i] += " // " + name
			return
		}
	}
	decs.End = append(decs.End, "// "+name)
}

func containsIdent(s, name string) bool {
	if name == "" {
		return false
	}
	sr := []rune(strings.ToLower(s))
	nr := []rune(strings.ToLower(name))
	for i := 0; i+len(nr) <= len(sr); i++ {
		if string(sr[i:i+len(nr)]) != name {
			continue
		}
		if i > 0 && isIdentChar(sr[i-1]) {
			continue
		}
		if i+len(nr) < len(sr) && isIdentChar(sr[i+len(nr)]) {
			continue
		}
		return true
	}
	return false
}

func isIdentChar(r rune) bool {
	return r == '_' || unicode.IsLetter(r) || unicode.IsDigit(r)
}
