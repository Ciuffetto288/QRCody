package main

import (
	"embed"
	"log"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/options/mac"

	"github.com/Ciuffetto288/QRCody/internal/applang"
)

//go:embed all:frontend/dist
var assets embed.FS

func main() {
	app := NewApp()
	err := wails.Run(&options.App{
		Title:            "QRcody",
		Width:            1340,
		Height:           880,
		MinWidth:         1100,
		MinHeight:        720,
		AssetServer:      &assetserver.Options{Assets: assets},
		BackgroundColour: &options.RGBA{R: 244, G: 245, B: 247, A: 1},
		OnStartup:        app.startup,
		Bind:             []interface{}{app},
		DragAndDrop:      &options.DragAndDrop{EnableFileDrop: true},
		Mac: &mac.Options{
			TitleBar: mac.TitleBarHiddenInset(),
			About: &mac.AboutInfo{
				Title:   "QRcody",
				Message: applang.T("Generatore QR offline\n\nTutto sul tuo computer, nessun dato inviato in rete.", "Offline QR generator\n\nEverything runs on your computer. No data is sent over the network."),
			},
		},
	})
	if err != nil {
		log.Fatal(err)
	}
}
