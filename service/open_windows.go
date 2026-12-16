//go:build windows

package service

import (
	"os/exec"
	"syscall"
)

func buildOpenFileCmd(path string) (*exec.Cmd, error) {
	cmd := exec.Command("cmd", "/C", "start", "", path)
	cmd.SysProcAttr = &syscall.SysProcAttr{
		HideWindow: true,
	}
	return cmd, nil
}

func buildOpenDirectoryCmd(path string, isDir bool) (*exec.Cmd, error) {
	if isDir {
		return exec.Command("explorer", path), nil
	}
	return exec.Command("explorer", "/select,"+path), nil
}
