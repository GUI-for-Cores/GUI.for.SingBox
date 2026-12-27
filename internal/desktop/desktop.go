// Package desktop assembles the Wails application and its native services.
package desktop

import (
	"io/fs"
	"log/slog"
	"runtime"
	"strings"

	"guiforcores/build"
	"guiforcores/internal/assets"
	"guiforcores/internal/platform"

	"github.com/wailsapp/wails/v3/pkg/application"
)

func Run(args []string, frontend fs.FS, appIcon, trayIcon []byte) error {
	info, err := build.ReadInfo()
	if err != nil {
		return err
	}
	env, err := loadEnvironment(info, args)
	if err != nil {
		return err
	}
	cfg := loadSettings(env.DataDir)
	s := &Service{env: env, frontend: frontend}
	rolling := cfg.RollingRelease && !strings.Contains(env.AppVersion, "dev")

	app := application.New(application.Options{
		Name:        env.AppName,
		Description: info.Copyright,
		Icon:        appIcon,
		Logger:      slog.Default(),
		Assets: application.AssetOptions{
			Handler:    application.AssetFileServerFS(frontend),
			Middleware: assets.Middleware(env.DataDir, rolling),
		},
		Windows:        application.WindowsOptions{WebviewBrowserPath: platform.FixedWebViewPath(env.DataDir)},
		Mac:            application.MacOptions{ActivationPolicy: application.ActivationPolicyAccessory},
		Linux:          application.LinuxOptions{ProgramName: env.AppName},
		SingleInstance: s.singleInstance(cfg.MultipleInstance),
		ShouldQuit:     s.shouldQuit,
	})
	s.app = app
	s.window = app.Window.NewWithOptions(windowOptions(env, cfg, app.Env.Info().Debug))
	s.bindEvents()
	if runtime.GOOS == "linux" {
		trayIcon = appIcon
	}
	s.registerServices(trayIcon, info.ProductName, info.CompanyName)
	return app.Run()
}
