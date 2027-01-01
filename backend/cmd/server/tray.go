//go:build tray

package main

import (
	"embed"
	"log"
	"os"
	"os/signal"
	"runtime"
	"strings"
	"syscall"

	"fyne.io/systray"
	"github.com/waite1x/mocker/internal/application"
	"github.com/waite1x/mocker/internal/trayicon"
)

//go:embed assets/reqmocker.ico assets/reqmocker-icon.png
var trayAssets embed.FS

func configureTrayDefaults() {
	if strings.TrimSpace(os.Getenv("REQMOCKER_HOST")) == "" {
		_ = os.Setenv("REQMOCKER_HOST", "127.0.0.1")
	}
}

func runTray(app *application.Application) bool {
	if !shouldOpenBrowser() {
		return false
	}

	iconName := "assets/reqmocker-icon.png"
	if runtime.GOOS == "windows" {
		iconName = "assets/reqmocker.ico"
	}
	icon, err := trayAssets.ReadFile(iconName)
	if err != nil {
		log.Printf("cannot load tray icon: %v", err)
		return false
	}

	target := managementURL(app.Config)
	signals := make(chan os.Signal, 1)
	signal.Notify(signals, os.Interrupt, syscall.SIGTERM)
	defer signal.Stop(signals)

	systray.Run(func() {
		systray.SetTemplateIcon(trayicon.Template, icon)
		systray.SetTitle("ReqMocker")
		systray.SetTooltip("ReqMocker")

		status := systray.AddMenuItem("ReqMocker 服务正在运行", "")
		status.Disable()
		systray.AddSeparator()
		openPage := systray.AddMenuItem("打开管理页面", target)
		systray.AddSeparator()
		quit := systray.AddMenuItem("退出 ReqMocker", "关闭服务并退出")

		if err := openBrowser(target); err != nil {
			log.Printf("continuing without opening a browser: %v", err)
		}

		go func() {
			for {
				select {
				case <-openPage.ClickedCh:
					if err := openBrowser(target); err != nil {
						log.Printf("open management page: %v", err)
					}
				case <-quit.ClickedCh:
					systray.Quit()
					return
				case err := <-app.Done:
					if err != nil {
						log.Printf("server stopped: %v", err)
					}
					systray.Quit()
					return
				case <-signals:
					systray.Quit()
					return
				}
			}
		}()
	}, func() {})

	return true
}
