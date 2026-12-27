package desktop

import (
	"flag"
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"

	"guiforcores/build"
	"guiforcores/internal/platform"
)

type Environment struct {
	AppID        string `json:"appId"`
	AppName      string `json:"appName"`
	AppVersion   string `json:"appVersion"`
	AppPath      string `json:"appPath"`
	BasePath     string `json:"basePath"`
	DataDir      string `json:"dataDir"`
	OS           string `json:"os"`
	Arch         string `json:"arch"`
	IsPrivileged bool   `json:"isPrivileged"`

	Args       []string `json:"args"`
	LaunchArgs []string `json:"launchArgs"`
	minimised  bool
}

func loadEnvironment(info build.Info, args []string) (*Environment, error) {
	exe, err := os.Executable()
	if err != nil {
		return nil, fmt.Errorf("locate executable: %w", err)
	}
	env := Environment{
		AppID:      info.ProductName,
		AppName:    filepath.Base(exe),
		AppPath:    applicationPath(exe, runtime.GOOS),
		AppVersion: "v" + info.Version,
		BasePath:   filepath.ToSlash(filepath.Dir(exe)),
		OS:         runtime.GOOS,
		Arch:       runtime.GOARCH,
	}
	dataDir, portable, restartFrom := env.parseArgs(args)
	platform.WaitForExit(restartFrom)
	if err := env.initDataDir(dataDir, portable); err != nil {
		return nil, err
	}
	env.IsPrivileged, _ = platform.IsPrivileged()
	return &env, nil
}

func applicationPath(exe, platform string) string {
	if platform == "darwin" {
		bundle, ok := strings.CutSuffix(filepath.ToSlash(filepath.Dir(exe)), "/Contents/MacOS")
		if ok && strings.HasSuffix(bundle, ".app") {
			return bundle
		}
	}
	return exe
}

func (env *Environment) initDataDir(dir string, portable bool) error {
	// Portable data sits beside the executable or the entire macOS bundle.
	root := filepath.Dir(env.AppPath)

	if dir == "" {
		dir = "data"
		if _, err := os.Stat(filepath.Join(root, dir)); err != nil && !portable {
			if userDir, err := defaultDataDir(env.AppID); err == nil {
				dir = userDir
			}
		}
	}
	if !filepath.IsAbs(dir) {
		dir = filepath.Join(root, dir)
	}

	if err := os.MkdirAll(dir, os.ModePerm); err != nil {
		return fmt.Errorf("create data directory %q: %w", dir, err)
	}

	if realDir, err := filepath.EvalSymlinks(dir); err == nil {
		dir = realDir
	}

	env.DataDir = filepath.ToSlash(filepath.Clean(dir))
	return nil
}

func (env *Environment) parseArgs(args []string) (dataDir string, portable bool, restartFrom int) {
	env.LaunchArgs = slices.Clone(args)
	fs := flag.NewFlagSet(env.AppName, flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	fs.StringVar(&dataDir, "data-dir", "", "data directory")
	fs.BoolVar(&portable, "portable", false, "keep data next to the app")
	fs.IntVar(&restartFrom, "restart-from", 0, "pid of the instance to wait for")
	fs.Func("window-start-state", "normal or minimised", func(v string) error {
		switch strings.ToLower(v) {
		case "normal":
			env.minimised = false
		case "minimised":
			env.minimised = true
		default:
			slog.Warn("Ignoring unknown --window-start-state", "value", v)
		}
		return nil
	})

	// Skip positional and unknown args, e.g. macOS -psn_* and deep links
	for len(args) > 0 {
		_ = fs.Parse(args)
		if rest := fs.Args(); len(rest) < len(args) {
			args = rest
		} else {
			args = args[1:]
		}
	}

	// Kept for restart and autostart
	env.Args = []string{}
	fs.Visit(func(f *flag.Flag) {
		if f.Name == "data-dir" || f.Name == "portable" {
			env.Args = append(env.Args, "--"+f.Name+"="+f.Value.String())
		}
	})

	return dataDir, portable, restartFrom
}

func defaultDataDir(appID string) (string, error) {
	switch runtime.GOOS {
	case "linux":
		if dataHome := os.Getenv("XDG_DATA_HOME"); filepath.IsAbs(dataHome) {
			return filepath.Join(dataHome, appID), nil
		}
		home, err := os.UserHomeDir()
		return filepath.Join(home, ".local", "share", appID), err
	case "windows":
		localAppData, err := os.UserCacheDir()
		return filepath.Join(localAppData, appID), err
	default:
		configDir, err := os.UserConfigDir()
		return filepath.Join(configDir, appID), err
	}
}
