package search

import (
	"cmp"
	"reflect"
	"strconv"
	"strings"

	"github.com/egoist/mygo/i18n"
	"github.com/egoist/mygo/ui"
	"github.com/theopenbee/openbee/desktop/internal/api"
	"github.com/theopenbee/openbee/desktop/internal/icons"
	"github.com/theopenbee/openbee/desktop/internal/kit"
	"github.com/theopenbee/openbee/desktop/internal/l10n"
	"github.com/theopenbee/openbee/desktop/internal/model"
	"github.com/theopenbee/openbee/desktop/internal/store"
	"github.com/theopenbee/openbee/desktop/internal/theme"
	"github.com/theopenbee/openbee/desktop/internal/views/route"
	"github.com/theopenbee/openbee/desktop/internal/views/settings"
	"github.com/theopenbee/openbee/desktop/internal/views/shortcuts"
	"github.com/theopenbee/openbee/desktop/locales"
)

type Kind int

const (
	KindConversation Kind = iota
	KindPanel
	KindNewWorker
	KindNewConversation
	KindShortcuts
	KindSettings
	KindPlugin
)

const idJoin = ":"

type Target struct {
	Kind  Kind
	Value string
}

type Entry struct {
	Item   kit.PaletteItem
	Target Target
}

type Input struct {
	Conversations []api.ConversationSummary
	Workers       map[string]api.Worker
	Current       string
	Plugins       []api.PluginStatus
	Catalog       []api.CatalogPlugin
	Lang          string
	CanStartOver  bool
}

var panels = []struct {
	tab, icon string
	label     func() string
}{
	{route.PanelConstraints, "list-checks", locales.ChatPanelTabsConstraints},
	{route.PanelPermissions, "shield-check", locales.ChatPanelTabsPermissions},
	{route.PanelEnv, "variable", locales.ChatPanelTabsEnv},
}

var sections = []struct {
	id, icon string
	label    func() string
}{
	{settings.SectionEnv, "key-round", locales.EnvConfigNavTitle},
	{settings.SectionSystem, "sliders-horizontal", locales.SystemSettingsTitle},
	{settings.SectionStorage, "hard-drive", locales.StorageSettingsTitle},
	{settings.SectionPlugins, "puzzle", locales.PluginsTitle},
	{settings.SectionAbout, "info", locales.AboutTitle},
}

func Entries(in Input) []Entry {
	var out []Entry
	add := func(target Target, item kit.PaletteItem) {
		item.ID = itemID(target)
		out = append(out, Entry{Item: item, Target: target})
	}
	conversations := locales.QuickSearchGroupsConversations()
	for _, conv := range in.Conversations {
		target := Target{KindConversation, conv.ID}
		if conv.ID == api.BeeConversation {
			add(target, kit.PaletteItem{Label: locales.ChatBeeLabel(), Group: conversations, Logo: true})
			continue
		}
		w, ok := in.Workers[conv.WorkerID]
		if !ok {
			continue
		}
		item := kit.PaletteItem{Label: w.Name, Description: strings.Join(strings.Fields(w.Description), " "), Group: conversations, Icon: "bot"}
		if w.Engine != "" {
			item.Keywords = []string{w.Engine}
		}
		add(target, item)
	}
	actions := locales.QuickSearchGroupsActions()
	if in.CanStartOver {
		add(Target{Kind: KindNewConversation}, kit.PaletteItem{Label: locales.ChatNewConversation(), Group: actions, Icon: "square-pen",
			Keys: shortcuts.NewConversation.Caps()})
	}
	add(Target{Kind: KindNewWorker}, kit.PaletteItem{Label: locales.ChatNewWorker(), Group: actions, Icon: "plus",
		Keys: shortcuts.NewWorker.Caps()})
	add(Target{Kind: KindShortcuts}, kit.PaletteItem{Label: locales.ShortcutsTitle(), Group: actions, Icon: "keyboard",
		Keys: shortcuts.ShowShortcuts.Caps()})
	if id, isWorker := api.ConversationWorkerID(in.Current); isWorker {
		if w, ok := in.Workers[id]; ok {
			for _, p := range panels {
				add(Target{KindPanel, p.tab}, kit.PaletteItem{Label: p.label(), Group: w.Name, Icon: p.icon, Keywords: []string{w.Name}})
			}
		}
	}
	group := locales.QuickSearchGroupsSettings()
	for _, s := range sections {
		item := kit.PaletteItem{Label: s.label(), Group: group, Icon: s.icon, Keywords: []string{locales.NavSettings()}}
		if s.id == settings.SectionEnv {
			item.Keys = shortcuts.OpenSettings.Caps()
		}
		add(Target{KindSettings, s.id}, item)
	}
	plugins := locales.QuickSearchGroupsPlugins()
	for _, p := range in.Plugins {
		add(Target{KindPlugin, p.ID}, kit.PaletteItem{Label: cmp.Or(l10n.Localized(p.Name, in.Lang), p.ID),
			Description: l10n.Localized(p.Description, in.Lang), Group: plugins, Icon: "puzzle", Glyph: icons.Plugin(model.PluginIcon(p, in.Catalog)),
			Keywords: []string{p.ID}})
	}
	return out
}

func itemID(t Target) string {
	return strconv.Itoa(int(t.Kind)) + idJoin + t.Value
}

func targetOf(id string) (Target, bool) {
	kind, value, ok := strings.Cut(id, idJoin)
	n, err := strconv.Atoi(kind)
	if !ok || err != nil {
		return Target{}, false
	}
	return Target{Kind: Kind(n), Value: value}, true
}

type Actions struct {
	OpenConversation func(cid string)
	OpenPanel        func(tab string)
	NewWorker        func()
	NewConversation  func()
	ShowShortcuts    func()
	OpenSettings     func(section, plugin string)
}

type Palette struct {
	s    *store.Store
	act  Actions
	open *ui.Signal[bool]
}

func New(s *store.Store, act Actions) *Palette {
	return &Palette{s: s, act: act, open: ui.NewSignal(false)}
}

func (p *Palette) Open() bool {
	return p.open.Peek()
}

func (p *Palette) Toggle() {
	p.open.Set(!p.open.Peek())
}

func (p *Palette) Close() {
	p.open.Set(false)
}

type loadKey struct {
	open     bool
	revision uint64
}

func (p *Palette) input(current string, canStartOver bool) Input {
	byID := p.s.WorkerMap()
	in := Input{Workers: byID, Current: current, Lang: i18n.Locale(), CanStartOver: canStartOver}
	if p.s.Conversations.Loaded {
		in.Conversations = model.SortConversations(model.VisibleConversations(p.s.Conversations.Data, byID), byID)
	}
	if list := p.s.Plugins().List; list.Loaded {
		in.Plugins = list.Data
	}
	if catalog := p.s.Plugins().Catalog; catalog.Loaded {
		in.Catalog = catalog.Data.Plugins
	}
	return in
}

func (p *Palette) View(tk theme.Tokens, current func() string, canStartOver func() bool) {
	ui.Watch(func() loadKey {
		if !p.open.Get() {
			return loadKey{}
		}
		p.s.Track()
		return loadKey{open: true, revision: p.s.Revision()}
	}, func(k, _ loadKey) {
		if !k.open {
			return
		}
		p.s.Conversations.Ensure()
		p.s.Workers.Ensure()
		p.s.Plugins().List.Ensure()
	})
	entries := ui.NewMemoFunc(func() []Entry {
		if !p.open.Get() {
			return nil
		}
		p.s.Track()
		return Entries(p.input(current(), canStartOver()))
	}, func(a, b []Entry) bool { return reflect.DeepEqual(a, b) })
	items := func() []kit.PaletteItem {
		list := entries.Get()
		out := make([]kit.PaletteItem, len(list))
		for i, e := range list {
			out[i] = e.Item
		}
		return out
	}
	choose := func(it kit.PaletteItem) {
		if t, ok := targetOf(it.ID); ok {
			p.run(t)
		}
	}
	opts := kit.PaletteOpts{
		Label: locales.QuickSearchTitle(), Placeholder: locales.QuickSearchPlaceholder(), Keys: shortcuts.QuickSearch.Caps(),
		OnPanel: func(panel ui.Element) {
			shortcuts.QuickSearch.On(panel, p.Close)
			shortcuts.ShowShortcuts.On(panel, func() {
				p.Close()
				p.act.ShowShortcuts()
			})
		},
	}
	kit.CommandPalette(tk, p.open, items, opts, choose)
}

func (p *Palette) run(t Target) {
	switch t.Kind {
	case KindConversation:
		p.act.OpenConversation(t.Value)
	case KindPanel:
		p.act.OpenPanel(t.Value)
	case KindNewWorker:
		p.act.NewWorker()
	case KindNewConversation:
		p.act.NewConversation()
	case KindShortcuts:
		p.act.ShowShortcuts()
	case KindSettings:
		p.act.OpenSettings(t.Value, "")
	case KindPlugin:
		p.act.OpenSettings(settings.SectionPlugins, t.Value)
	}
}
