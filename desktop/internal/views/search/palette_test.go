package search

import (
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/theopenbee/openbee/desktop/internal/store/storetest"
	"github.com/theopenbee/openbee/desktop/internal/theme"
	"github.com/theopenbee/openbee/desktop/internal/views/settings"
	"github.com/theopenbee/openbee/desktop/internal/views/shortcuts"
	"github.com/theopenbee/openbee/desktop/locales"
)

func TestPaletteRunsTheChosenEntry(t *testing.T) {
	if err := theme.RegisterFonts(); err != nil {
		t.Fatalf("register fonts: %v", err)
	}
	st, _, fix := storetest.New(t, nil)
	var opened []string
	p := New(st, Actions{OpenSettings: func(section, plugin string) { opened = append(opened, section+"/"+plugin) }})
	tt := ui.NewTester(func() {
		theme.Install()
		p.View(theme.Adaptive(), func() string { return "" }, func() bool { return false })
	}, 1000, 700)
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	settle := func() {
		fix.Settle(t)
		tt.Frame()
	}
	p.Toggle()
	settle()
	if !p.Open() {
		t.Fatal("Toggle did not open the palette")
	}
	if _, ok := tt.Find(locales.QuickSearchTitle()); !ok {
		t.Fatalf("palette search missing; texts %q", tt.Texts())
	}
	tt.Type(locales.AboutTitle())
	settle()
	tt.Key(0, ui.KeyEnter)
	settle()
	if want := []string{settings.SectionAbout + "/"}; !slices.Equal(opened, want) {
		t.Fatalf("opened %q, want %q", opened, want)
	}
	if p.Open() {
		t.Fatal("palette stayed open after choosing")
	}
	p.Toggle()
	settle()
	if _, ok := tt.Find(locales.AboutTitle()); !ok {
		t.Fatalf("reopened palette lost its entries; texts %q", tt.Texts())
	}
	tt.Key(shortcuts.QuickSearch.Mods, shortcuts.QuickSearch.Key)
	settle()
	if p.Open() {
		t.Fatal("the quick search shortcut left the palette open")
	}
	p.Toggle()
	settle()
	p.Close()
	settle()
	if _, ok := tt.Find(locales.QuickSearchTitle()); ok {
		t.Fatal("Close left the palette shown")
	}
	if u := tt.Untracked(); len(u) > 0 {
		t.Fatalf("untracked: %v", u)
	}
}
