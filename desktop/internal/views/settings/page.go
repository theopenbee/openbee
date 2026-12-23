package settings

import (
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/theopenbee/openbee/desktop/internal/kit"
	"github.com/theopenbee/openbee/desktop/internal/store"
	"github.com/theopenbee/openbee/desktop/internal/theme"
	"github.com/theopenbee/openbee/desktop/internal/views/route"
	"github.com/theopenbee/openbee/desktop/locales"
)

const (
	SectionEnv     = "env"
	SectionSystem  = "system"
	SectionStorage = "storage"
	SectionPlugins = "plugins"
	SectionAbout   = "about"
)

const (
	contentPadNarrow = 24
	contentPadWide   = 32
	contentFade      = 240 * time.Millisecond
)

var (
	easeEnter     = ui.CubicBezier(0.16, 1, 0.3, 1)
	contentFadeIn = s.Of(
		s.Enter(s.Opacity(0)),
		ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: contentFade, Ease: easeEnter}, Opacity: true, ExitDuration: -1}),
	)
)

type section struct {
	id    string
	icon  string
	title func() string
	nav   func() string
}

var sections = []section{
	{SectionEnv, "key-round", locales.EnvConfigTitle, locales.EnvConfigNavTitle},
	{SectionSystem, "sliders-horizontal", locales.SystemSettingsTitle, locales.SystemSettingsTitle},
	{SectionStorage, "hard-drive", locales.StorageSettingsTitle, locales.StorageSettingsTitle},
	{SectionPlugins, "puzzle", locales.PluginsTitle, locales.PluginsTitle},
	{SectionAbout, "info", locales.AboutTitle, locales.AboutTitle},
}

type place struct {
	section string
	plugin  string
}

type Page struct {
	s          *store.Store
	router     route.Nav
	leave      func()
	shown      bool
	section    string
	pluginID   string
	pluginsTab *ui.Signal[int]
	setup      *setupState
	revealed   string
	wide       func() bool
	width      func() float32
}

func New(s *store.Store, nav route.Nav, leave func()) *Page {
	return &Page{
		s: s, router: nav, leave: leave, section: SectionEnv,
		pluginsTab: ui.NewSignal(tabMarket), setup: newSetupState(),
		wide: func() bool { return false }, width: func() float32 { return 0 },
	}
}

func Routable(path string) bool {
	rest, ok := strings.CutPrefix(path, route.SettingsPath+"/")
	if !ok {
		return false
	}
	id, plugin, nested := strings.Cut(rest, "/")
	if id == SectionPlugins && nested {
		return plugin != "" && !strings.Contains(plugin, "/")
	}
	return !nested && current(id).id == id
}

func (d *Page) Open(id, pluginID string) {
	d.show(current(id).id, pluginID, tabMarket)
}

func (d *Page) show(id, pluginID string, tab int) {
	d.pluginsTab.Set(tab)
	d.router.Push(route.Settings(id, pluginID))
}

func (d *Page) Hide() {
	if !d.shown {
		return
	}
	d.shown = false
	d.revealed = ""
	d.syncPolling()
}

func (d *Page) syncPolling() {
	p := d.s.Plugins()
	shown := d.shown && d.section == SectionPlugins
	if !shown || d.pluginID == "" {
		p.Watch("")
	}
	p.SetActive(shown)
	d.syncSetup()
}

func current(id string) section {
	for _, sec := range sections {
		if sec.id == id {
			return sec
		}
	}
	return sections[0]
}

func (d *Page) choose(id string) {
	d.show(id, "", tabMarket)
}

func (d *Page) contentPad() float32 {
	if d.wide() {
		return contentPadWide
	}
	return contentPadNarrow
}

func (d *Page) contentWidth() float32 {
	return d.width()
}

func (d *Page) ensure(loads ...func()) {
	ui.Watch(func() uint64 {
		d.s.Track()
		return d.s.Revision()
	}, func(uint64, uint64) {
		for _, load := range loads {
			load()
		}
	})
}

func (d *Page) View(section func() string, plugin func() string) {
	c := ui.Current()
	tk := theme.Adaptive()
	size := c.Size()
	wide := ui.NewMemo(func() bool { return size.Get().Width >= theme.BreakTwoPane })
	width := ui.NewMemo(func() float32 {
		w := size.Get().Width
		pad := float32(contentPadNarrow)
		if wide.Get() {
			w -= theme.SidebarWidth + sidebarBorder
			pad = contentPadWide
		}
		return min(w, theme.SettingsColumnMax) - 2*pad
	})
	d.wide, d.width = wide.Get, width.Get
	at := ui.NewMemo(func() place { return place{current(section()).id, plugin()} })
	ui.Watch(at.Get, func(p, _ place) {
		d.shown = true
		d.section, d.pluginID = p.section, p.plugin
		d.syncPolling()
	})
	ui.Watch(d.setup.open.Get, func(open, _ bool) {
		if !open {
			d.syncSetup()
		}
	})
	ui.Shortcut(0, ui.KeyEscape, d.leave)
	active := func() string { return at.Get().section }
	ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Stretch), s.Background(tk.Background)).Children(func() {
		ui.Show(wide, func() { d.sidebar(tk, active) })
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.MinHeight(0)).Children(func() {
			d.header(tk, active)
			ui.Show(kit.Not(wide.Get), func() { d.nav(tk, active) })
			d.content(tk, at)
		})
	})
}

func (d *Page) content(tk theme.Tokens, at *ui.Memo[place]) {
	ui.DynamicOn(at.Get, func(p place) {
		ui.ScrollView().Style(s.Grow(1), s.Shrink(1), s.MinWidth(0), s.MinHeight(0), contentFadeIn).Children(func() {
			ui.Column().Style(s.Align(s.Center)).Children(func() {
				ui.Column().Style(s.Width(s.Percent(100)), s.MaxWidth(theme.SettingsColumnMax), s.Padding(d.contentPad), s.MinWidth(0), s.FontSize(textSize)).Children(func() {
					switch p.section {
					case SectionSystem:
						d.system(tk)
					case SectionStorage:
						d.storage(tk)
					case SectionPlugins:
						d.plugins(tk, p.plugin)
					case SectionAbout:
						d.about(tk)
					default:
						d.env()
					}
				})
			})
		})
	})
}
