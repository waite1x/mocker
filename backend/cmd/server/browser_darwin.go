//go:build darwin

package main

import "os/exec"

func desktopBrowserAvailable() bool { return true }

func openBrowser(target string) error {
	command := exec.Command("open", target)
	if err := command.Start(); err != nil {
		return err
	}
	go func() { _ = command.Wait() }()
	return nil
}
