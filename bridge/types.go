package bridge

import (
	"context"
	"net/http"

	"github.com/wailsapp/wails/v2/pkg/menu"
	"github.com/wailsapp/wails/v2/pkg/options"
)

// App struct
type App struct {
	Ctx     context.Context
	AppMenu *menu.Menu
}

type EnvResult struct {
	IsStartup    bool   `json:"-"`
	PreventExit  bool   `json:"-"`
	WebviewPath  string `json:"-"`
	AppId        string `json:"appId"`
	AppName      string `json:"appName"`
	AppVersion   string `json:"appVersion"`
	BasePath     string `json:"basePath"`
	DataDir      string `json:"dataDir"`
	OS           string `json:"os"`
	ARCH         string `json:"arch"`
	IsPrivileged bool   `json:"isPrivileged"`

	Args             []string                 `json:"args"`
	LaunchArgs       []string                 `json:"launchArgs"`
	WindowStartState options.WindowStartState `json:"-"`
}

type RequestOptions struct {
	Proxy     string
	Insecure  bool
	Redirect  bool
	Timeout   int
	CancelId  string
	FileField string
	Sha256    string
	Stream    string
	Mode      string // Binary / Text
}

type ExecOptions struct {
	PidFile           string
	LogFile           string
	StopOutputKeyword string
	WorkingDirectory  string
	Env               map[string]string
}

type Range struct {
	Start *int64
	End   *int64
}

type IOOptions struct {
	Mode  string // Binary / Text
	Range string // "start-end" / "start-" / "-end"
}

type FlagResult struct {
	Flag bool   `json:"flag"`
	Data string `json:"data"`
}

type InterfaceAddress struct {
	Name     string `json:"name"`
	Address  string `json:"address"`
	Family   string `json:"family"`
	Internal bool   `json:"internal"`
}

type InterfaceAddressesResult struct {
	Flag  bool               `json:"flag"`
	Data  []InterfaceAddress `json:"data"`
	Error string             `json:"error"`
}

type ServerOptions struct {
	Cert          string
	Key           string
	StaticPath    string
	StaticRoute   string
	StaticHeaders map[string]string
	UploadPath    string
	UploadRoute   string
	UploadHeaders map[string]string
	MaxUploadSize int64
}

type NetOptions struct {
	Mode    string // Binary / Text
	Timeout int
}

type HTTPResult struct {
	Flag    bool        `json:"flag"`
	Status  int         `json:"status"`
	Headers http.Header `json:"headers"`
	Body    string      `json:"body"`
	URL     string      `json:"url"`
}

type AppConfig struct {
	WebviewGpuPolicy  int  `yaml:"webviewGpuPolicy"`
	ContentProtection bool `yaml:"contentProtection"`
	Width             int  `yaml:"width"`
	Height            int  `yaml:"height"`
	MultipleInstance  bool `yaml:"multipleInstance"`
	RollingRelease    bool `yaml:"rollingRelease" default:"true"`
	SystemTitleBar    bool `yaml:"systemTitleBar"`
}

type TrayContent struct {
	Icon    string `json:"icon,omitempty"`
	Title   string `json:"title,omitempty"`
	Tooltip string `json:"tooltip,omitempty"`
}

type WriteTracker struct {
	Total          int64
	Progress       int64
	LastEmitted    int64
	EmitThreshold  int64
	ProgressChange string
	App            *App
}

type MenuItem struct {
	Type      string     `json:"type"` // Menu Type: item / separator
	Text      string     `json:"text"`
	Tooltip   string     `json:"tooltip"`
	Event     string     `json:"event"`
	Children  []MenuItem `json:"children"`
	Hidden    bool       `json:"hidden"`
	Checked   bool       `json:"checked"`
	Checkable bool       `json:"checkable"`
}
