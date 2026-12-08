package main

import (
	"log"

	embeddeddecks "com.github.yzh44yzh/canon_d/decks"
	"com.github.yzh44yzh/canon_d/internal/mobile"
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
)

const appID = "com.github.yzh44yzh.canond"

func main() {
	application := app.NewWithID(appID)
	snapshot, err := embeddeddecks.LoadEmbedded()
	if err == nil {
		var window fyne.Window
		window, err = mobile.NewWindow(application, snapshot, nil)
		if err == nil {
			window.Resize(fyne.NewSize(430, 850))
			window.ShowAndRun()

			return
		}
	}

	showStartupError(application, err)
}

func showStartupError(application fyne.App, err error) {
	log.Printf("Canon D startup failed: %v", err)
	window := application.NewWindow("Canon D — Startup Error")
	message := widget.NewLabel("Canon D could not start.\n\n" + err.Error())
	message.Wrapping = fyne.TextWrapWord
	window.SetContent(container.NewVScroll(message))
	window.Resize(fyne.NewSize(430, 850))
	window.ShowAndRun()
}
