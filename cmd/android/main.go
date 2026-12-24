package main

import (
	_ "embed"
	"errors"
	"log"

	embeddeddecks "com.github.yzh44yzh/canon_d/decks"
	"com.github.yzh44yzh/canon_d/internal/mobile"
	"com.github.yzh44yzh/canon_d/internal/model"
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
)

const appID = "com.github.yzh44yzh.canond"

//go:embed Icon.png
var canonDIcon []byte

func main() {
	application := app.NewWithID(appID)
	application.SetIcon(fyne.NewStaticResource("Icon.png", canonDIcon))

	snapshot, err := embeddeddecks.LoadEmbedded()
	if err == nil {
		var window fyne.Window
		window, err = start(application, snapshot)
		if err == nil {
			window.Resize(fyne.NewSize(430, 850))
			window.ShowAndRun()

			return
		}
	}

	showStartupError(application, err)
}

func start(application fyne.App, snapshot []model.Deck) (fyne.Window, error) {
	store, err := mobile.OpenHistory(application)
	if err != nil {
		return nil, err
	}

	window, err := mobile.NewWindowWithHistory(application, snapshot, store)
	if err != nil {
		return nil, errors.Join(err, store.Close())
	}

	return window, nil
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
