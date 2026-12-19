//go:build windows

package main

import (
	"os"
	"os/exec"
	"strings"
	"syscall"
)

func desktopBrowserAvailable() bool {
	return !strings.EqualFold(strings.TrimSpace(os.Getenv("SESSIONNAME")), "Services")
}

func openBrowser(target string) error {
	command := exec.Command("rundll32.exe", "url.dll,FileProtocolHandler", target)
	command.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	if err := command.Start(); err != nil {
		return err
	}
	go func() { _ = command.Wait() }()
	return nil
}
