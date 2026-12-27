package tray

import (
	"log/slog"
	"os"
	"runtime"

	"github.com/wailsapp/wails/v3/pkg/application"
)

type Content struct {
	Icon    string `json:"icon,omitempty"`
	Title   string `json:"title,omitempty"`
	Tooltip string `json:"tooltip,omitempty"`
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

type Actions struct {
	Resolve             func(string) string
	SetTitle            func(string)
	Show, Restart, Exit func()
	Click               func(string)
}

type Service struct {
	native  *application.SystemTray
	menu    *application.Menu
	actions Actions
}

func New(app *application.App, icon []byte, initialLabel, initialTooltip string, actions Actions) *Service {
	// Keep recovery actions available until the frontend has loaded its menus.
	menu := app.Menu.New()
	menu.Add("Show").SetTooltip("Show").OnClick(func(*application.Context) { actions.Show() })
	menu.Add("Restart").SetTooltip("Restart").OnClick(func(*application.Context) { actions.Restart() })
	menu.Add("Exit").SetTooltip("Exit").OnClick(func(*application.Context) { actions.Exit() })
	t := &Service{native: app.SystemTray.New().SetIcon(icon).SetMenu(menu), menu: menu, actions: actions}
	if runtime.GOOS == "linux" && initialLabel != "" {
		t.native.SetLabel(initialLabel)
	}
	t.native.SetTooltip(initialTooltip)

	// Wails opens the attached menu on right click, and on left click on
	// macOS when there is no custom click handler.
	if runtime.GOOS != "darwin" {
		t.native.OnClick(actions.Show)
	}
	return t
}

func (t *Service) Update(content Content) {
	t.update(content, nil)
}

func (t *Service) UpdateMenus(menus []MenuItem) {
	t.update(Content{}, &menus)
}

func (t *Service) UpdateAndMenus(content Content, menus []MenuItem) {
	t.update(content, &menus)
}

func (t *Service) update(content Content, menus *[]MenuItem) {
	var icon []byte
	if content.Icon != "" {
		var err error
		icon, err = os.ReadFile(t.actions.Resolve(content.Icon))
		if err != nil {
			slog.Warn("Read tray icon", "error", err)
		}
	}
	application.InvokeSync(func() { t.apply(content, icon, menus) })
}

// apply runs on the native event thread. Nil keeps the current menu,
// whereas a pointer to an empty slice clears it.
func (t *Service) apply(content Content, icon []byte, menus *[]MenuItem) {
	if menus != nil {
		clearTrayMenu(t.menu)
		addTrayItems(t.menu, *menus, t.actions.Click)
		t.native.SetMenu(t.menu)
	}
	if len(icon) > 0 {
		t.native.SetIcon(icon)
	}
	if content.Title != "" {
		t.native.SetLabel(content.Title)
		t.actions.SetTitle(content.Title)
	}
	if content.Tooltip != "" {
		t.native.SetTooltip(content.Tooltip)
	}
}

func clearTrayMenu(menu *application.Menu) {
	// Clear retires only the direct children. Also release nested item IDs
	// while keeping callbacks alive for any popup that is still on screen.
	for i := 0; menu.ItemAt(i) != nil; i++ {
		if sub := menu.ItemAt(i).GetSubmenu(); sub != nil {
			clearTrayMenu(sub)
		}
	}
	menu.Clear()
}

func addTrayItems(menu *application.Menu, items []MenuItem, click func(string)) {
	for _, entry := range items {
		if entry.Hidden {
			continue
		}
		switch entry.Type {
		case "separator":
			menu.AddSeparator()
		case "item":
			var item *application.MenuItem
			switch {
			case len(entry.Children) > 0:
				item = application.NewSubMenuItem(entry.Text).SetChecked(entry.Checked)
				addTrayItems(item.GetSubmenu(), entry.Children, click)
				menu.Append(application.NewMenuFromItems(item))
			case entry.Checkable || entry.Checked:
				item = menu.AddCheckbox(entry.Text, entry.Checked)
			default:
				item = menu.Add(entry.Text)
			}
			item.SetTooltip(entry.Tooltip)
			if entry.Event != "" {
				event := entry.Event
				item.OnClick(func(*application.Context) { click(event) })
			}
		}
	}
}
