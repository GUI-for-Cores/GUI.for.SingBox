package desktop

import (
	"log/slog"
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

// settings contains only the user preferences required before the UI starts.
type settings struct {
	WebViewGPUPolicy  int  `yaml:"webviewGpuPolicy"`
	ContentProtection bool `yaml:"contentProtection"`
	Width             int  `yaml:"width"`
	Height            int  `yaml:"height"`
	MultipleInstance  bool `yaml:"multipleInstance"`
	RollingRelease    bool `yaml:"rollingRelease"`
	SystemTitleBar    bool `yaml:"systemTitleBar"`
}

func loadSettings(dir string) settings {
	var config settings
	data, err := os.ReadFile(filepath.Join(dir, "user.yaml"))
	if err == nil {
		err = yaml.Unmarshal(data, &config)
	}
	if err != nil && !os.IsNotExist(err) {
		slog.Warn("Read user settings", "error", err)
	}
	if config.Width <= 0 {
		config.Width = 800
	}
	if config.Height <= 0 {
		config.Height = 540
	}
	return config
}
