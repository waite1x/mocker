//go:build linux

package main

import (
	"os"
	"os/exec"
	"strings"
)

func desktopBrowserAvailable() bool {
	hasDisplay := strings.TrimSpace(os.Getenv("DISPLAY")) != "" ||
		strings.TrimSpace(os.Getenv("WAYLAND_DISPLAY")) != ""
	_, err := exec.LookPath("xdg-open")
	return hasDisplay && err == nil
}

func openBrowser(target string) error {
	command := exec.Command("xdg-open", target)
	if err := command.Start(); err != nil {
		return err
	}
	go func() { _ = command.Wait() }()
	return nil
}
