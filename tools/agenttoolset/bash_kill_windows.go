//go:build windows

package agenttoolset

import (
	"os"
	"syscall"
)

func newSessionAttr() *syscall.SysProcAttr { return nil }

func killGroup(int) {}

func duplicate(*os.File) *os.File { return nil }
