package main

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"golang.org/x/tools/go/packages"
)

type loadedFile struct {
	path    string
	fset    *token.FileSet
	astFile *ast.File
	info    *types.Info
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
		if strings.HasSuffix(pkg.ID, ".test") {
			continue
		}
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
