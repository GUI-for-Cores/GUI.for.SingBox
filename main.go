package main

import (
	"embed"
	"log/slog"
	"os"

	"guiforcores/internal/desktop"
)

//go:embed all:frontend/dist
var assets embed.FS

//go:embed frontend/dist/favicon.ico
var trayIcon []byte

//go:embed build/appicon.png
var appIcon []byte

func main() {
	if err := desktop.Run(os.Args[1:], assets, appIcon, trayIcon); err != nil {
		slog.Error("Desktop application failed", "error", err)
		os.Exit(1)
	}
}
