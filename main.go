package main

import (
	"embed"
	"log"

	"github.com/spectrasonic117/ProjectTracker/internal/desktop"
	"github.com/wailsapp/wails/v3/pkg/application"
)

// Astro emits assets under _astro, which Go omits from directory embeds without all:.
//go:embed all:dist
var assets embed.FS

//go:embed build/icon.png
var icon []byte

func main() {
	service := &desktop.Service{}
	app := application.New(application.Options{
		Name:        "ProjectTracker",
		Description: "Project board",
		Icon:        icon,
		Services:    []application.Service{application.NewService(service)},
		Assets:      application.AssetOptions{Handler: application.AssetFileServerFS(assets)},
		Mac:         application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
	})
	service.Window = app.Window.NewWithOptions(application.WebviewWindowOptions{
		Title: "ProjectTracker", URL: "/", Width: 1280, Height: 800, MinWidth: 940, MinHeight: 600,
	})
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
