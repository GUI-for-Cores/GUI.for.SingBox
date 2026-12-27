package desktop

import "github.com/wailsapp/wails/v3/pkg/application"

func init() {
	application.RegisterEvent[[]string]("onLaunchApp")
	application.RegisterEvent[string]("onMenuItemClick")
	application.RegisterEvent[application.Void]("onBeforeExitApp")
	application.RegisterEvent[application.Void]("onExitApp")
	application.RegisterEvent[application.Void]("desktop:launch-ready")
}
