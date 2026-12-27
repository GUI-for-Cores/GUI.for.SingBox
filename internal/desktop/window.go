package desktop

import (
	"runtime"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
)

func windowOptions(env *Environment, cfg settings, debug bool) application.WebviewWindowOptions {
	background := application.BackgroundTypeTranslucent
	if runtime.GOOS == "linux" {
		background = application.BackgroundTypeSolid
	}
	options := application.WebviewWindowOptions{
		Title:                    env.AppName,
		URL:                      "/",
		MinWidth:                 600,
		MinHeight:                400,
		Width:                    cfg.Width,
		Height:                   cfg.Height,
		Frameless:                runtime.GOOS != "darwin" && !cfg.SystemTitleBar,
		Hidden:                   env.minimised,
		BackgroundType:           background,
		BackgroundColour:         application.NewRGBA(255, 255, 255, 1),
		ContentProtectionEnabled: cfg.ContentProtection,
		Windows:                  application.WindowsWindow{BackdropType: application.Acrylic},
		Mac: application.MacWindow{
			TitleBar: application.MacTitleBarHiddenInset,
			Backdrop: application.MacBackdropTranslucent,
		},
		Linux:                      application.LinuxWindow{WebviewGpuPolicy: application.WebviewGpuPolicy(cfg.WebViewGPUPolicy)},
		OpenInspectorOnStartup:     debug,
		DevToolsEnabled:            true,
		DefaultContextMenuDisabled: true,
	}
	if runtime.GOOS != "darwin" {
		options.KeyBindings = map[string]func(application.Window){
			"Ctrl+Shift+F12": application.Window.OpenDevTools,
		}
	}
	return options
}

func (s *Service) bindEvents() {
	app, window := s.app, s.window
	app.Event.On("desktop:launch-ready", func(*application.CustomEvent) { s.flushLaunches() })
	// Also cover reloads initiated by the webview itself.
	window.RegisterHook(events.Common.WindowRuntimeReady, func(*application.WindowEvent) {
		s.PrepareReload()
	})
	window.RegisterHook(events.Common.WindowClosing, func(event *application.WindowEvent) {
		if !s.shouldCloseWindow() {
			event.Cancel()
		}
	})
	if runtime.GOOS == "darwin" {
		s.createMacOSMenus()
		app.Event.OnApplicationEvent(events.Common.ApplicationLaunchedWithUrl, func(e *application.ApplicationEvent) {
			s.launch([]string{e.Context().URL()})
		})
	}
}

func (s *Service) createMacOSMenus() {
	menu := s.app.Menu.New()
	appMenu := menu.AddSubmenu("App")
	appMenu.AddRole(application.About)
	appMenu.AddSeparator()
	appMenu.Add("Show").SetAccelerator("CmdOrCtrl+S").OnClick(func(*application.Context) { s.ShowMainWindow() })
	appMenu.Add("Hide").SetAccelerator("CmdOrCtrl+H").OnClick(func(*application.Context) { s.window.Hide() })
	appMenu.AddSeparator()
	appMenu.Add("Quit").SetAccelerator("CmdOrCtrl+Q").OnClick(func(*application.Context) { s.app.Quit() })
	menu.AddRole(application.EditMenu)
	s.app.Menu.Set(menu)
}
