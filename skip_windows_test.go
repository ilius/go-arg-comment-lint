//go:build windows

package main

import "testing"

func TestSkippedFuncsWindows(t *testing.T) {
	checkSkippedSource(t, windowsSkippedCode, []string{
		"syscall.(*LazyProc).Call",
		"syscall.(*Proc).Call",
		"syscall.SyscallN",
	})
}

const windowsSkippedCode = `package main

import "syscall"

func zv[T any]() T {
	var v T
	return v
}

func main() {
	zv[*syscall.Proc]().Call(1, 2, 3)
	zv[*syscall.LazyProc]().Call(1, 2, 3)
	syscall.SyscallN(0, 1, 2)
}
`
