package desktop

import (
	"os"
	"runtime"

	"guiforcores/internal/files"
	"guiforcores/internal/geoip"
	"guiforcores/internal/network"
	"guiforcores/internal/notifications"
	"guiforcores/internal/process"
	"guiforcores/internal/server"
	"guiforcores/internal/systemproxy"
	"guiforcores/internal/tray"

	"github.com/wailsapp/wails/v3/pkg/application"
)

// Register services after creating the native window and before app.Run.
// Wails shuts them down in reverse order, so the servers stop before the client.
func (s *Service) registerServices(icon []byte, label, tooltip string) {
	app := s.app
	openFileManager := app.Env.OpenFileManager
	if runtime.GOOS == "linux" {
		// Avoid blocking the GTK main thread inside Wails's OpenFileManager grace wait.
		openFileManager = func(path string, _ bool) error {
			if _, err := os.Stat(path); err != nil {
				return err
			}
			return app.Browser.OpenFile(path)
		}
	}
	fileService := &files.Service{
		BasePath:        s.env.BasePath,
		DataDir:         s.env.DataDir,
		OpenFileManager: openFileManager,
		OpenFile:        app.Browser.OpenFile,
		OpenURL:         app.Browser.OpenURL,
	}
	resolve := fileService.AbsolutePath
	client := &network.Client{Resolve: resolve, Emit: app.Event.Emit}

	app.RegisterService(application.NewService(s))
	app.RegisterService(application.NewService(notifications.New()))
	app.RegisterService(application.NewService(fileService))
	app.RegisterService(application.NewService(client))
	app.RegisterService(application.NewService(&process.Runner{Resolve: resolve, Emit: app.Event.Emit}))
	app.RegisterService(application.NewService(&server.Registry{
		Resolve: resolve,
		Emit:    app.Event.Emit,
		Client:  client,
	}))
	app.RegisterService(application.NewService(&geoip.Registry{Resolve: resolve}))
	app.RegisterService(application.NewService(&systemproxy.Service{}))
	app.RegisterService(application.NewService(tray.New(app, icon, label, tooltip, tray.Actions{
		Resolve:  resolve,
		SetTitle: func(title string) { s.window.SetTitle(title) },
		Show:     s.ShowMainWindow,
		Restart: func() {
			if err := s.RestartApp(s.env.IsPrivileged); err != nil {
				app.Logger.Error("Restart app", "error", err)
			}
		},
		Exit:  s.ExitApp,
		Click: func(id string) { app.Event.Emit("onMenuItemClick", id) },
	})))
}
