//go:build unix

package main

import "testing"

func TestSkippedFuncsUnix(t *testing.T) {
	checkSkippedSource(t, unixSkippedCode, []string{
		"syscall.UnixRights",
	})
}

const unixSkippedCode = `package main

import "syscall"

func main() {
	syscall.UnixRights(1, 2, 3)
}
`
