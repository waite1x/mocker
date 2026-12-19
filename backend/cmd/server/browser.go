package main

import (
	"os"
	"strings"
)

func shouldOpenBrowser() bool {
	if os.Getenv("REQMOCKER_HEADLESS") == "1" {
		return false
	}
	if _, err := os.Stat("/.dockerenv"); err == nil {
		return false
	}
	if _, err := os.Stat("/run/.containerenv"); err == nil {
		return false
	}
	if strings.TrimSpace(os.Getenv("container")) != "" {
		return false
	}
	if content, err := os.ReadFile("/proc/1/cgroup"); err == nil {
		cgroups := strings.ToLower(string(content))
		for _, marker := range []string{"docker", "containerd", "kubepods", "lxc"} {
			if strings.Contains(cgroups, marker) {
				return false
			}
		}
	}
	return desktopBrowserAvailable()
}
