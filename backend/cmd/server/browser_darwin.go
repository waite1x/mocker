//go:build darwin

package main

import (
	"os"
	"os/exec"
)

func desktopBrowserAvailable() bool {
	return os.Getenv("SSH_CONNECTION") == "" && os.Getenv("SSH_TTY") == "" && os.Getenv("CI") == ""
}

func openBrowser(target string) error {
	command := exec.Command("open", target)
	if err := command.Start(); err != nil {
		return err
	}
	go func() { _ = command.Wait() }()
	return nil
}
