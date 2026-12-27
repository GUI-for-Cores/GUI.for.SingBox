package desktop

import (
	"context"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"sync"
	"sync/atomic"

	"guiforcores/internal/assets"
	"guiforcores/internal/platform"

	"github.com/wailsapp/wails/v3/pkg/application"
)

// Service handles the lifetime of the desktop application and its main window.
type Service struct {
	env      *Environment
	frontend fs.FS
	app      *application.App
	window   *application.WebviewWindow
	quitting atomic.Bool
	started  atomic.Bool

	launchMu sync.Mutex
	ready    bool
	pending  [][]string
}

func (s *Service) ServiceStartup(context.Context, application.ServiceOptions) error {
	assets.Extract(s.frontend, s.env.DataDir)
	return nil
}

func (s *Service) IsStartup() bool {
	return !s.started.Swap(true)
}

func (s *Service) ExitApp() {
	s.quitting.Store(true)
	s.app.Quit()
}

func (s *Service) RestartApp(admin bool) error {
	exePath := filepath.Join(s.env.BasePath, s.env.AppName)
	args := append(slices.Clone(s.env.Args), "--restart-from="+strconv.Itoa(os.Getpid()))

	// The new instance waits for this one to exit and release the single-instance lock
	if err := platform.StartApp(exePath, args, admin, s.env.IsPrivileged); err != nil {
		return err
	}

	s.ExitApp()
	return nil
}

func (s *Service) Environment() Environment { return *s.env }

func (*Service) Getenv(key string) string { return os.Getenv(key) }

func (s *Service) ShowMainWindow() {
	s.window.Show()
	s.window.UnMinimise()
	s.window.Focus()
}

func (s *Service) shouldQuit() bool {
	if s.quitting.Load() || !s.isReady() {
		return true
	}
	s.app.Event.Emit("onExitApp")
	return false
}

func (s *Service) shouldCloseWindow() bool {
	if s.quitting.Load() || !s.isReady() {
		return true
	}
	s.app.Event.Emit("onBeforeExitApp")
	return false
}
