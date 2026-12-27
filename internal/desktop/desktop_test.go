package desktop

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestApplicationPath(t *testing.T) {
	if got := applicationPath("/Applications/GUI.for.SingBox.app/Contents/MacOS/GUI.for.SingBox", "darwin"); got != "/Applications/GUI.for.SingBox.app" {
		t.Fatalf("darwin bundle path = %q", got)
	}
	if got := applicationPath("/usr/local/bin/GUI.for.SingBox", "darwin"); got != "/usr/local/bin/GUI.for.SingBox" {
		t.Fatalf("darwin bare exe = %q", got)
	}
	if got := applicationPath(`C:\App\GUI.for.SingBox.exe`, "windows"); got != `C:\App\GUI.for.SingBox.exe` {
		t.Fatalf("windows exe = %q", got)
	}
}

func TestParseArgs(t *testing.T) {
	env := &Environment{AppName: "GUI.for.SingBox"}
	input := []string{
		"-psn_0_12345",
		"--data-dir=/tmp/custom",
		"sing-box://import-remote-profile?url=https://example.com",
		"--portable",
		"--restart-from=42",
		"--window-start-state=minimised",
	}

	dataDir, portable, restartFrom := env.parseArgs(input)
	if dataDir != "/tmp/custom" {
		t.Fatalf("dataDir = %q, want /tmp/custom", dataDir)
	}
	if !portable {
		t.Fatal("portable = false, want true")
	}
	if restartFrom != 42 {
		t.Fatalf("restartFrom = %d, want 42", restartFrom)
	}
	if !env.minimised {
		t.Fatal("minimised = false, want true")
	}
	if !reflect.DeepEqual(env.LaunchArgs, input) {
		t.Fatalf("LaunchArgs = %v, want %v", env.LaunchArgs, input)
	}
	wantPersisted := []string{"--data-dir=/tmp/custom", "--portable=true"}
	if !reflect.DeepEqual(env.Args, wantPersisted) {
		t.Fatalf("Args = %v, want %v", env.Args, wantPersisted)
	}
}

func TestInitDataDirPortableAndExplicit(t *testing.T) {
	root := t.TempDir()
	env := &Environment{
		AppID:   "GUI.for.SingBox",
		AppPath: filepath.Join(root, "GUI.for.SingBox"),
	}
	if err := env.initDataDir("", true); err != nil {
		t.Fatalf("initDataDir portable: %v", err)
	}
	want, _ := filepath.EvalSymlinks(filepath.Join(root, "data"))
	if env.DataDir != filepath.ToSlash(want) {
		t.Fatalf("DataDir = %q, want %q", env.DataDir, filepath.ToSlash(want))
	}

	custom := filepath.Join(root, "custom-profile")
	if err := env.initDataDir(custom, false); err != nil {
		t.Fatalf("initDataDir explicit: %v", err)
	}
	wantCustom, _ := filepath.EvalSymlinks(custom)
	if env.DataDir != filepath.ToSlash(wantCustom) {
		t.Fatalf("DataDir = %q, want %q", env.DataDir, filepath.ToSlash(wantCustom))
	}
}

func TestLoadSettingsDefaultsAndOverrides(t *testing.T) {
	dir := t.TempDir()
	cfg := loadSettings(dir)
	if cfg.Width != 800 || cfg.Height != 540 {
		t.Fatalf("default size = %dx%d, want 800x540", cfg.Width, cfg.Height)
	}

	yamlContent := "width: 1024\nheight: 768\ncontentProtection: true\nsystemTitleBar: true\n"
	if err := os.WriteFile(filepath.Join(dir, "user.yaml"), []byte(yamlContent), 0o644); err != nil {
		t.Fatal(err)
	}
	cfg = loadSettings(dir)
	if cfg.Width != 1024 || cfg.Height != 768 || !cfg.ContentProtection || !cfg.SystemTitleBar {
		t.Fatalf("unexpected parsed settings: %+v", cfg)
	}
}

func TestIsStartupOnce(t *testing.T) {
	s := &Service{}
	if !s.IsStartup() {
		t.Fatal("first IsStartup() = false, want true")
	}
	if s.IsStartup() {
		t.Fatal("second IsStartup() = true, want false")
	}
}

func TestAllowCloseAndQuitBeforeFrontendReady(t *testing.T) {
	s := &Service{}
	if !s.shouldCloseWindow() {
		t.Fatal("shouldCloseWindow() = false before frontend ready, want true")
	}
	if !s.shouldQuit() {
		t.Fatal("shouldQuit() = false before frontend ready, want true")
	}

	s.quitting.Store(true)
	s.ready = true
	if !s.shouldCloseWindow() || !s.shouldQuit() {
		t.Fatal("expected quitting=true to always allow close and quit")
	}
}

func TestLaunchQueueAcrossReloads(t *testing.T) {
	s := &Service{}
	for _, phase := range []string{"startup", "reload", "second reload"} {
		if s.isReady() || !s.shouldCloseWindow() || !s.shouldQuit() {
			t.Fatalf("%s: loading page must not intercept close or quit", phase)
		}
		want := [][]string{{phase, "first"}, {phase, "second"}}
		s.launch(want[0])
		s.PrepareReload() // The webview can signal a new document while launches are pending.
		s.launch(want[1])
		if got := s.takePendingLaunches(); !reflect.DeepEqual(got, want) {
			t.Fatalf("%s: got launches %v, want %v", phase, got, want)
		}
		if !s.isReady() || len(s.takePendingLaunches()) != 0 {
			t.Fatalf("%s: expected a ready page and an empty queue", phase)
		}
		s.PrepareReload()
	}
}
