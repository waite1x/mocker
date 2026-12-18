package main

import (
	"log"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/waite1x/mocker/internal/application"
	"github.com/waite1x/mocker/internal/desktop"
)

func main() {
	app, err := application.Start(nil)
	if err != nil {
		log.Fatal(err)
	}
	defer app.Close()
	mygo.App.WhenReady(func() {
		mygo.NewWindow(mygo.WindowOptions{
			Title: "Mock API Studio", Width: 1220, Height: 820, MinWidth: 900, MinHeight: 600,
			Content: ui.View(func() {
				desktop.View(app, func(source string) { mygo.Theme.SetSource(mygo.ThemeSource(source)) })
			}),
		})
	})
	if err := mygo.App.Run(); err != nil {
		log.Print(err)
	}
}
