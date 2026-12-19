package main

import (
	"bytes"
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"os"

	"github.com/dave/dst"
	"github.com/dave/dst/decorator"
)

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
	if shouldSkipArgsForFunc(info, call) {
		return true
	}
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
		name := builtin.Name()
		return skippedFuncs[name] && !enabledFuncs[name]
	}
	fn, ok := obj.(*types.Func)
	if !ok || fn.Pkg() == nil {
		return false
	}
	key := funcKey(fn)
	return skippedFuncs[key] && !enabledFuncs[key]
}

func shouldSkipArgsForFunc(info *types.Info, call *ast.CallExpr) bool {
	if len(skippedArgFuncs) == 0 {
		return false
	}
	if name := calleeName(call.Fun); name != "" && skippedArgFuncs[name] {
		return true
	}
	if info == nil {
		return false
	}
	var obj types.Object
	switch fun := unwrapCallee(call.Fun).(type) {
	case *ast.Ident:
		obj = info.Uses[fun]
	case *ast.SelectorExpr:
		obj = info.Uses[fun.Sel]
		if obj == nil {
			if sel := info.Selections[fun]; sel != nil {
				obj = sel.Obj()
			}
		}
	}
	switch o := obj.(type) {
	case *types.Builtin:
		return skippedArgFuncs[o.Name()]
	case *types.Func:
		if o.Pkg() == nil {
			return false
		}
		return skippedArgFuncs[funcKey(o)] ||
			skippedArgFuncs[o.Pkg().Name()+"."+o.Name()]
	}
	return false
}

func calleeName(expr ast.Expr) string {
	switch fun := unwrapCallee(expr).(type) {
	case *ast.Ident:
		return fun.Name
	case *ast.SelectorExpr:
		return fun.Sel.Name
	}
	return ""
}

func unwrapCallee(expr ast.Expr) ast.Expr {
	for {
		switch e := expr.(type) {
		case *ast.ParenExpr:
			expr = e.X
		case *ast.IndexExpr:
			expr = e.X
		case *ast.IndexListExpr:
			expr = e.X
		default:
			return expr
		}
	}
}

func funcKey(fn *types.Func) string {
	orig := fn.Origin()
	pkgPath := orig.Pkg().Path()
	if sig, ok := orig.Type().(*types.Signature); ok && sig.Recv() != nil {
		recv := types.TypeString(sig.Recv().Type(), func(*types.Package) string { return "" })
		return pkgPath + ".(" + recv + ")." + orig.Name()
	}
	return pkgPath + "." + orig.Name()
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
