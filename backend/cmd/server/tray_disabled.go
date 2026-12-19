//go:build !tray

package main

import "github.com/waite1x/mocker/internal/application"

func configureTrayDefaults() {}

func runTray(*application.Application) bool { return false }
