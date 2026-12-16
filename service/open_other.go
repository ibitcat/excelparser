//go:build !windows

package service

import (
	"os/exec"
	"path/filepath"
	"runtime"
)

func buildOpenFileCmd(path string) (*exec.Cmd, error) {
	if runtime.GOOS == "darwin" {
		return exec.Command("open", path), nil
	}
	return exec.Command("xdg-open", path), nil
}

func buildOpenDirectoryCmd(path string, isDir bool) (*exec.Cmd, error) {
	dirPath := path
	if !isDir {
		dirPath = filepath.Dir(path)
	}
	if runtime.GOOS == "darwin" {
		if isDir {
			return exec.Command("open", dirPath), nil
		}
		return exec.Command("open", "-R", path), nil
	}
	return exec.Command("xdg-open", dirPath), nil
}
