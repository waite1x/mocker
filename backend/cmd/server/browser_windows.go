//go:build windows

package main

import (
	"os/exec"
	"syscall"
)

func openBrowser(target string) error {
	command := exec.Command("rundll32.exe", "url.dll,FileProtocolHandler", target)
	command.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	if err := command.Start(); err != nil {
		return err
	}
	go func() { _ = command.Wait() }()
	return nil
}

func desktopBrowserAvailable() bool { return true }
