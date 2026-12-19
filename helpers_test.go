package main

import (
	"go/ast"
	"strings"
	"testing"

	"github.com/dave/dst"
)

func TestContainsIdent(t *testing.T) {
	tests := []struct {
		text string
		name string
		want bool
	}{
		{"// alpha", "alpha", true},
		{"// ALPHA", "alpha", true},
		{"// maxlen", "MaxLen", true},
		{"// maxLen", "MaxLen", true},
		{"// alpha", "Alpha", true},
		{"// alpha1", "alpha", false},
		{"// alpha_one", "alpha", false},
		{"// myalpha", "alpha", false},
		{"// beta-alpha", "alpha", true},
		{"// beta alpha", "alpha", true},
		{"// alphabeta", "alpha", false},
		{"", "alpha", false},
		{"// alpha", "", false},
		{"// hue", "h", true},
		{"// saturation", "s", true},
		{"// beta", "a", false},
		{"// α beta", "α", true},
	}
	for _, tt := range tests {
		if got := containsIdent(tt.text, tt.name); got != tt.want {
			t.Errorf("containsIdent(%q, %q) = %v, want %v", tt.text, tt.name, got, tt.want)
		}
	}
}

func TestFindComma(t *testing.T) {
	tests := []struct {
		name string
		src  string
		want int
	}{
		{
			name: "simple",
			src:  "1, 2",
			want: 1,
		},
		{
			name: "block comment before comma",
			src:  "1 /* , */ , 2",
			want: strings.LastIndex("1 /* , */ , 2", ","),
		},
		{
			name: "line comment before comma",
			src:  "1 // ,\n , 2",
			want: strings.LastIndex("1 // ,\n , 2", ","),
		},
		{
			name: "comma only in block comment",
			src:  "1 /* , */ 2",
			want: -1,
		},
		{
			name: "comma only in line comment",
			src:  "1 // ,",
			want: -1,
		},
		{
			name: "no comma",
			src:  "1 + 2",
			want: -1,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := findComma([]byte(tt.src), 0, len(tt.src)); got != tt.want {
				t.Errorf("findComma(%q) = %d, want %d", tt.src, got, tt.want)
			}
		})
	}
}

func TestRemoveDecoration(t *testing.T) {
	decs := dst.Decorations{"// a", "// b"}
	if !removeDecoration(&decs, "// b") {
		t.Fatal("expected decoration to be removed")
	}
	if len(decs) != 1 || decs[0] != "// a" {
		t.Errorf("unexpected decorations: %v", decs)
	}
	if removeDecoration(&decs, "// missing") {
		t.Error("expected missing decoration not to be removed")
	}
	if len(decs) != 1 {
		t.Errorf("decorations changed unexpectedly: %v", decs)
	}
	var empty dst.Decorations
	if removeDecoration(&empty, "// missing") {
		t.Error("expected empty decorations to return false")
	}
}

func TestAddArgComment(t *testing.T) {
	t.Run("empty", func(t *testing.T) {
		decs := &dst.NodeDecs{}
		addArgComment(decs, "ctx")
		if !equalStrings([]string(decs.End), []string{"// ctx"}) {
			t.Errorf("unexpected decorations: %v", decs.End)
		}
	})

	t.Run("append to existing line comment", func(t *testing.T) {
		decs := &dst.NodeDecs{End: dst.Decorations{"// first", "// existing"}}
		addArgComment(decs, "ctx")
		want := []string{"// first", "// existing // ctx"}
		if !equalStrings([]string(decs.End), want) {
			t.Errorf("unexpected decorations: %v", decs.End)
		}
	})

	t.Run("block comment only", func(t *testing.T) {
		decs := &dst.NodeDecs{End: dst.Decorations{"/* block */"}}
		addArgComment(decs, "ctx")
		want := []string{"/* block */", "// ctx"}
		if !equalStrings([]string(decs.End), want) {
			t.Errorf("unexpected decorations: %v", decs.End)
		}
	})
}

func TestHasArgName(t *testing.T) {
	tests := []struct {
		name string
		decs dst.NodeDecs
		want bool
	}{
		{
			name: "start",
			decs: dst.NodeDecs{Start: dst.Decorations{"// alpha"}},
			want: true,
		},
		{
			name: "end",
			decs: dst.NodeDecs{End: dst.Decorations{"// ALPHA"}},
			want: true,
		},
		{
			name: "missing",
			decs: dst.NodeDecs{Start: dst.Decorations{"// beta"}, End: dst.Decorations{"// gamma"}},
			want: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := hasArgName(&tt.decs, "alpha"); got != tt.want {
				t.Errorf("hasArgName() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestArgNamesNilInfo(t *testing.T) {
	got := argNames(nil, &ast.CallExpr{}, 3)
	if len(got) != 3 {
		t.Fatalf("expected 3 names, got %v", got)
	}
	for _, name := range got {
		if name != "" {
			t.Errorf("expected empty name, got %q", name)
		}
	}
}

func TestShouldSkipCallNilInfo(t *testing.T) {
	call := &ast.CallExpr{Fun: ast.NewIdent("foo")}
	if shouldSkipCall(nil, call) {
		t.Error("expected shouldSkipCall to return false for nil info")
	}
}
