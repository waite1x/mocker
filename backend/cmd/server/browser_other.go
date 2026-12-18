//go:build !windows && !darwin && !linux

package main

func desktopBrowserAvailable() bool { return false }

func openBrowser(string) error { return nil }
