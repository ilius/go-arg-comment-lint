package main

import (
	"os"
	"path/filepath"

	"github.com/BurntSushi/toml"
)

var ignoredArgNames = map[string]bool{}

var enableArgsInValue = true

var enableFuncValues = false

var enabledFuncs = map[string]bool{}

var skippedArgFuncs = map[string]bool{}

type config struct {
	SkipArgs  []string `toml:"skip-args"`
	SkipArgs2 []string `toml:"skip_args"`

	SkipFuncs  []string `toml:"skip-funcs"`
	SkipFuncs2 []string `toml:"skip_funcs"`

	EnableArgsInValue     bool `toml:"enable-args-in-value"`
	EnableArgsInValue2    bool `toml:"enable_args_in_value"`
	ArgsInValue           bool `toml:"args-in-value"`
	ArgsInValue2          bool `toml:"args_in_value"`
	SkipArgsInValue       bool `toml:"skip-args-in-value"`
	SkipArgsInValue2      bool `toml:"skip_args_in_value"`
	EnableSkipArgsInValue bool `toml:"enable-skip-args-in-value"`
	EnableArgInValue      bool `toml:"enable-arg-in-value"`
	EnableArgInValue2     bool `toml:"enable_arg_in_value"`
	ArgInValue            bool `toml:"arg-in-value"`
	ArgInValue2           bool `toml:"arg_in_value"`

	EnableFuncValues      bool `toml:"enable-func-values"`
	EnableFuncValues2     bool `toml:"enable_func_values"`
	EnableFuncValue       bool `toml:"enable-func-value"`
	EnableFuncValue2      bool `toml:"enable_func_value"`
	EnableInlineFuncs     bool `toml:"enable-inline-funcs"`
	EnableInlineFuncs2    bool `toml:"enable_inline_funcs"`
	EnableInlineFuncVals  bool `toml:"enable-inline-func-values"`
	EnableInlineFuncVals2 bool `toml:"enable_inline_func_values"`
	EnableFuncLiterals    bool `toml:"enable-func-literals"`
	EnableFuncLiterals2   bool `toml:"enable_func_literals"`
	EnableFuncLit         bool `toml:"enable-func-lit"`
	EnableFuncLit2        bool `toml:"enable_func_lit"`

	EnableFuncs         []string `toml:"enable-funcs"`
	EnableFuncs2        []string `toml:"enable_funcs"`
	EnableFunctions     []string `toml:"enable-functions"`
	EnableFunctions2    []string `toml:"enable_functions"`
	EnableSkippedFuncs  []string `toml:"enable-skipped-funcs"`
	EnableSkippedFuncs2 []string `toml:"enable_skipped_funcs"`
	EnableStdfuncs      []string `toml:"enable-std-funcs"`
	EnableStdfuncs2     []string `toml:"enable_std_funcs"`
}

func loadIgnoredArgNames() error {
	dir, err := os.Getwd()
	if err != nil {
		return err
	}
	for {
		path := filepath.Join(dir, ".arg-comment-lint.toml")
		if _, err := os.Stat(path); err == nil {
			var c config
			if _, err := toml.DecodeFile(path, &c); err != nil {
				return err
			}
			for _, names := range [][]string{c.SkipArgs, c.SkipArgs2} {
				for _, name := range names {
					if name != "" {
						ignoredArgNames[name] = true
					}
				}
			}
			for _, names := range [][]string{c.SkipFuncs, c.SkipFuncs2} {
				for _, name := range names {
					if name != "" {
						skippedArgFuncs[name] = true
					}
				}
			}
			if c.EnableArgsInValue || c.EnableArgsInValue2 ||
				c.ArgsInValue || c.ArgsInValue2 ||
				c.SkipArgsInValue || c.SkipArgsInValue2 ||
				c.EnableSkipArgsInValue ||
				c.EnableArgInValue || c.EnableArgInValue2 ||
				c.ArgInValue || c.ArgInValue2 {
				enableArgsInValue = true
			}
			if c.EnableFuncValues || c.EnableFuncValues2 ||
				c.EnableFuncValue || c.EnableFuncValue2 ||
				c.EnableInlineFuncs || c.EnableInlineFuncs2 ||
				c.EnableInlineFuncVals || c.EnableInlineFuncVals2 ||
				c.EnableFuncLiterals || c.EnableFuncLiterals2 ||
				c.EnableFuncLit || c.EnableFuncLit2 {
				enableFuncValues = true
			}
			for _, funcs := range [][]string{
				c.EnableFuncs, c.EnableFuncs2,
				c.EnableFunctions, c.EnableFunctions2,
				c.EnableSkippedFuncs, c.EnableSkippedFuncs2,
				c.EnableStdfuncs, c.EnableStdfuncs2,
			} {
				for _, name := range funcs {
					if name != "" {
						enabledFuncs[name] = true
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
