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
		false,
		"skip adding a comment when the argument's source text already contains the parameter name",
	)
	flag.BoolVar(
		enableArgsInValueFlag,
		"skip-args-in-value",
		false,
		"alias for -enable-args-in-value",
	)
	flag.BoolVar(
		enableArgsInValueFlag,
		"args-in-value",
		false,
		"alias for -enable-args-in-value",
	)
	flag.BoolVar(
		enableArgsInValueFlag,
		"arg-in-value",
		false,
		"alias for -enable-args-in-value",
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
	if *enableArgsInValueFlag {
		enableArgsInValue = true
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
