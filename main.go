package main

import (
	"flag"
	"fmt"
	"os"
)

func main() {
	write := flag.Bool(
		"w",   // name
		false, // value
		"write result back to source file instead of printing to stdout", // usage
	)
	enableArgsInValueFlag := flag.Bool(
		"enable-args-in-value",
		true,
		"skip adding a comment when the argument's source text already contains the parameter name",
	)
	flag.BoolVar(
		enableArgsInValueFlag,
		"skip-args-in-value",
		true,
		"alias for -enable-args-in-value",
	)
	flag.BoolVar(
		enableArgsInValueFlag,
		"args-in-value",
		true,
		"alias for -enable-args-in-value",
	)
	flag.BoolVar(
		enableArgsInValueFlag,
		"arg-in-value",
		true,
		"alias for -enable-args-in-value",
	)
	enableFuncValuesFlag := flag.Bool(
		"enable-func-values",
		false,
		"add comments to inline function literal arguments",
	)
	flag.BoolVar(
		enableFuncValuesFlag,
		"enable-func-value",
		false,
		"alias for -enable-func-values",
	)
	flag.BoolVar(
		enableFuncValuesFlag,
		"enable-inline-funcs",
		false,
		"alias for -enable-func-values",
	)
	flag.BoolVar(
		enableFuncValuesFlag,
		"enable-inline-func-values",
		false,
		"alias for -enable-func-values",
	)
	flag.BoolVar(
		enableFuncValuesFlag,
		"enable-func-literals",
		false,
		"alias for -enable-func-values",
	)
	flag.BoolVar(
		enableFuncValuesFlag,
		"enable-func-lit",
		false,
		"alias for -enable-func-values",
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
	if !*enableArgsInValueFlag {
		enableArgsInValue = false
	}
	if *enableFuncValuesFlag {
		enableFuncValues = true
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
