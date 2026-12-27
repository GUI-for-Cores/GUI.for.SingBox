package tray

import (
	"testing"

	"github.com/wailsapp/wails/v3/pkg/application"
)

func TestAddAndClearTrayItems(t *testing.T) {
	menu := application.NewMenu()
	var clicked []string

	addTrayItems(menu, []MenuItem{
		{Type: "item", Text: "Hidden", Event: "hidden", Hidden: true},
		{
			Type: "item",
			Text: "Parent",
			Children: []MenuItem{
				{Type: "item", Text: "Child", Event: "child-event", Checkable: true, Checked: true},
			},
		},
		{Type: "separator"},
		{Type: "item", Text: "Quit", Event: "quit-event"},
	}, func(id string) {
		clicked = append(clicked, id)
	})

	// Parent + Separator + Quit = 3 top-level items (Hidden skipped).
	count := 0
	for menu.ItemAt(count) != nil {
		count++
	}
	if count != 3 {
		t.Fatalf("top-level menu items = %d, want 3", count)
	}
	if sub := menu.ItemAt(0).GetSubmenu(); sub == nil || sub.ItemAt(0) == nil {
		t.Fatal("expected Parent item to contain Child submenu item")
	}

	clearTrayMenu(menu)
	if menu.ItemAt(0) != nil {
		t.Fatal("clearTrayMenu() did not clear root menu")
	}
	if len(clicked) != 0 {
		t.Fatalf("unexpected clicks during menu build: %v", clicked)
	}
}
