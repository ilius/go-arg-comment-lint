package main

import (
	"go/ast"
	"go/token"
	"strings"
	"unicode"

	"github.com/dave/dst"
)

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
		if !enableFuncValues && isFuncValue(call.Args[i]) {
			continue
		}
		if i < len(argTexts) && strings.EqualFold(argTexts[i], name) {
			continue
		}
		if enableArgsInValue && i < len(argTexts) &&
			strings.Contains(strings.ToLower(argTexts[i]), strings.ToLower(name)) {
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

func isFuncValue(expr dst.Expr) bool {
	for {
		paren, ok := expr.(*dst.ParenExpr)
		if !ok {
			break
		}
		expr = paren.X
	}
	_, ok := expr.(*dst.FuncLit)
	return ok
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
		if string(sr[i:i+len(nr)]) != string(nr) {
			continue
		}
		if i > 0 && isIdentChar(sr[i-1]) {
			continue
		}
		if i+len(nr) < len(sr) && isIdentChar(sr[i+len(nr)]) {
			if len(nr) == 1 {
				return true
			}
			continue
		}
		return true
	}
	return false
}

func isIdentChar(r rune) bool {
	return r == '_' || unicode.IsLetter(r) || unicode.IsDigit(r)
}
