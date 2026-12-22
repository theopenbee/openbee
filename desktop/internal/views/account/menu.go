package account

import (
	"cmp"
	"slices"
	"time"

	"github.com/egoist/mygo/i18n"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/theopenbee/openbee/desktop/internal/icons"
	"github.com/theopenbee/openbee/desktop/internal/kit"
	"github.com/theopenbee/openbee/desktop/internal/prefs"
	"github.com/theopenbee/openbee/desktop/internal/store"
	"github.com/theopenbee/openbee/desktop/internal/theme"
	"github.com/theopenbee/openbee/desktop/locales"
)

const (
	defaultName   = "admin"
	triggerHeight = 40
	triggerPad    = 4
	triggerPadEnd = 10
	triggerGap    = 8
	triggerFace   = 32
	triggerName   = 176
	triggerSize   = 14
	triggerArrow  = 16
	pressedMix    = 0.08
	mediumWeight  = 500

	menuWidth    = theme.SidebarWidth - theme.SidebarBorder - 2*theme.SidebarPad
	menuPad      = 3
	menuInset    = 8
	menuPadX     = 16
	menuGap      = 10
	menuSize     = 13
	menuGlyph    = 16
	rowHeight    = 36
	noteSize     = 11
	dangerTint   = 0.08
	chinese      = "zh"
	english      = "en"
	themeLight   = "light"
	themeDark    = "dark"
	themeSystem  = "system"
	toggleOff    = 0
	toggleOn     = 1
	fadeDuration = 160 * time.Millisecond
	arrowTurn    = 180
)

var (
	fade       = ui.Animation{Duration: fadeDuration, Ease: ui.CubicBezier(0.22, 1, 0.36, 1)}
	fadeColors = ui.Animate(&ui.Transition{Animation: fade, Colors: true})
	themes     = []string{themeLight, themeDark, themeSystem}
)

type entryPoint int

const (
	entryNone entryPoint = iota
	entryFirst
	entryLast
)

type Account struct {
	s        *store.Store
	updates  func()
	keys     func()
	open     *ui.Signal[bool]
	entry    entryPoint
	trigger  ui.Element
	items    map[entryPoint]ui.Element
	password *passwordForm
}

func New(s *store.Store, updates, keys func()) *Account {
	return &Account{s: s, updates: updates, keys: keys, open: ui.NewSignal(false), items: map[entryPoint]ui.Element{}, password: newPasswordForm()}
}

func (a *Account) Close() {
	a.entry = entryNone
	a.open.Set(false)
	a.password.reset()
}

func (a *Account) name() string {
	return cmp.Or(a.s.Prefs.Username, defaultName)
}

func (a *Account) View() {
	tk := theme.Adaptive()
	name := ui.NewMemo(store.Get(a.s, a.name))
	pressed := tk.SurfaceMuted.Mix(tk.Foreground, pressedMix)
	turn := ui.AnimateTo(func() float32 {
		if a.open.Get() {
			return arrowTurn
		}
		return 0
	}, ui.Snappy)
	a.trigger = ui.ButtonBase().Label(func() string { return locales.ArcUserMenuTrigger(name.Get()) }).Role(ui.RoleMenuButton).Expanded(a.open).
		Style(
			style.Height(triggerHeight), style.MinWidth(0), style.Shrink(1), style.Gap(triggerGap), style.Padding(triggerPad, triggerPadEnd, triggerPad, triggerPad), style.Radius(theme.RadiusPill),
			style.Background(tk.SurfaceMuted.Alpha(0)), style.When(a.open, style.Background(tk.SurfaceMuted)),
			style.Hover(style.Background(tk.SurfaceMuted)), style.Pressed(style.Background(pressed)), fadeColors,
		).Group()
	a.trigger.OnClick(func() { a.open.Set(!a.open.Peek()) }).
		OnShortcut(0, ui.KeyDown, func() { a.openAt(entryFirst) }).OnShortcut(0, ui.KeyUp, func() { a.openAt(entryLast) }).
		OnKey(func(ev ui.KeyEvent) bool {
			if ev.Mods != 0 || ev.Key != ui.KeyTab || !a.open.Peek() {
				return false
			}
			a.closeFromTab()
			return true
		})
	a.trigger.Children(func() {
		ui.DynamicOn(name.Get, func(n string) {
			kit.InitialsAvatar(tk, n, kit.AvatarSM).Style(style.Width(triggerFace), style.Height(triggerFace), style.TextColor(tk.TextSecondary))
		})
		ui.Text(name).Style(style.FontSize(triggerSize), style.FontWeight(style.Weight(mediumWeight)), style.SingleLine(true), style.MinWidth(0), style.MaxWidth(triggerName))
		ui.Icon(icons.Get("chevron-down")).Style(
			style.Width(triggerArrow), style.Height(triggerArrow), style.NoShrink(true),
			style.TextColor(tk.TextMuted), style.When(a.open, style.TextColor(tk.Foreground)), style.GroupHover(style.TextColor(tk.Foreground)),
			style.Rotate(turn.Get), fadeColors,
		)
	})
	kit.Popover(tk, a.trigger, a.open, menuWidth, func() { a.menu(tk) })
}

func (a *Account) openAt(entry entryPoint) {
	if a.open.Peek() {
		if item, ok := a.items[entry]; ok && item.Valid() {
			item.Focus()
		}
		return
	}
	a.entry = entry
	a.open.Set(true)
}

func (a *Account) closeFromTab() {
	a.open.Set(false)
	if a.trigger.Valid() {
		a.trigger.Focus()
	}
}

func (a *Account) menu(tk theme.Tokens) {
	ui.Column().Style(style.Padding(menuPad)).FocusGroup(ui.Vertical).Role(ui.RoleMenu).OnShortcut(0, ui.KeyTab, a.closeFromTab).Children(func() {
		a.item(tk, "key-round", locales.AccountChangePassword(), false, entryFirst, func() {
			a.open.Set(false)
			a.password.show()
		})
		a.item(tk, "refresh-cw", locales.AboutCheckUpdates(), false, entryNone, func() {
			a.open.Set(false)
			if a.updates != nil {
				a.updates()
			}
		})
		a.item(tk, "keyboard", locales.ShortcutsTitle(), false, entryNone, func() {
			a.open.Set(false)
			if a.keys != nil {
				a.keys()
			}
		})
		a.themeRow(tk)
		a.languageRow(tk)
		a.notificationsRow(tk)
		a.item(tk, "log-out", locales.ArcUserMenuSignOut(), true, entryLast, func() {
			a.open.Set(false)
			a.s.Logout()
		})
	})
}

func (a *Account) item(tk theme.Tokens, icon, text string, danger bool, entry entryPoint, onClick func()) {
	fg, glyph, tint := tk.Foreground, tk.TextSecondary, tk.SurfaceMuted
	if danger {
		fg, glyph, tint = tk.Danger, tk.Danger, tk.SurfaceRaised.Mix(tk.Danger, dangerTint)
	}
	item := ui.ButtonBase().Label(text).Role(ui.RoleMenuItem).Style(
		style.MinHeight(rowHeight), style.Padding(0, menuPadX, 0, menuPadX), style.Gap(menuGap), style.Align(style.Center), style.Justify(style.Start),
		style.Radius(theme.Concentric(theme.RadiusPanel, menuInset)), style.FontSize(menuSize),
		style.Background(tint.Alpha(0)), style.TextColor(fg),
		style.Hover(style.Background(tint)), style.Pressed(style.Background(tint)), style.FocusVisible(style.Background(tint)), fadeColors,
	).FocusRing(false).OnClick(onClick)
	if entry != entryNone {
		a.items[entry] = item
		if a.entry == entry {
			a.entry = entryNone
			item.AutoFocus()
		}
	}
	item.Children(func() {
		ui.Icon(icons.Get(icon)).Style(style.Width(menuGlyph), style.Height(menuGlyph), style.NoShrink(true), style.TextColor(glyph))
		ui.Text(text).Style(style.SingleLine(true))
	})
}

func (a *Account) row(tk theme.Tokens, icon, label string, note func() string, control func()) {
	ui.Row().Style(style.Height(rowHeight), style.Align(style.Center), style.Gap(menuGap), style.Padding(0, menuPadX, 0, menuPadX)).Children(func() {
		ui.Icon(icons.Get(icon)).Style(style.Width(menuGlyph), style.Height(menuGlyph), style.NoShrink(true), style.TextColor(tk.TextSecondary))
		ui.Column().Style(style.Grow(1), style.MinWidth(0)).Children(func() {
			ui.Text(label).Style(style.FontSize(menuSize), style.SingleLine(true), style.MinWidth(0))
			if note != nil {
				ui.Show(func() bool { return note() != "" }, func() {
					ui.Text(note).Style(style.FontSize(noteSize), style.TextColor(tk.TextMuted), style.SingleLine(true), style.MinWidth(0))
				})
			}
		})
		control()
	})
}

func follow(selected *ui.Signal[int], current func() int) {
	ui.Watch(current, func(v, _ int) { selected.Set(v) })
}

func (a *Account) themeRow(tk theme.Tokens) {
	current := store.Get(a.s, func() int { return max(0, slices.Index(themes, a.s.ThemePref())) })
	selected := ui.NewSignal(ui.Untrack(current))
	follow(selected, current)
	items := []kit.SegmentItem{
		{Icon: "sun", Tooltip: locales.ArcUserMenuThemesLight()},
		{Icon: "moon", Tooltip: locales.ArcUserMenuThemesDark()},
		{Icon: "monitor", Tooltip: locales.ArcUserMenuThemesSystem()},
	}
	a.row(tk, "sun-moon", locales.ArcUserMenuTheme(), nil, func() {
		kit.SegmentedCompact(tk, selected, locales.ArcUserMenuTheme(), items, kit.CompactOpts{}).Style(style.AlignSelf(style.Center), style.NoShrink(true)).OnChange(func() {
			a.s.SetTheme(themes[selected.Peek()])
		})
	})
}

func (a *Account) languageRow(tk theme.Tokens) {
	codes := []string{english, chinese}
	current := func() int {
		if i18n.Base(i18n.Locale()) == chinese {
			return 1
		}
		return 0
	}
	selected := ui.NewSignal(ui.Untrack(current))
	follow(selected, current)
	items := []kit.SegmentItem{{Text: "EN"}, {Text: "中文"}}
	a.row(tk, "languages", locales.ArcUserMenuLanguage(), nil, func() {
		kit.SegmentedCompact(tk, selected, locales.ArcUserMenuLanguage(), items, kit.CompactOpts{}).Style(style.AlignSelf(style.Center), style.NoShrink(true)).OnChange(func() {
			a.s.SetLanguage(codes[selected.Peek()])
		})
	})
}

func (a *Account) notificationNote() string {
	switch {
	case !a.s.NotificationsSupported():
		return locales.NotificationsUnavailableDesktop()
	case a.s.Prefs.NotificationsDenied:
		return locales.NotificationsUnavailableDeniedDesktop()
	}
	return ""
}

func (a *Account) notificationsRow(tk theme.Tokens) {
	note := ui.NewMemo(store.Get(a.s, a.notificationNote))
	current := store.Get(a.s, func() int {
		if a.notificationNote() == "" && a.s.Prefs.Notifications == prefs.NotificationsOn {
			return toggleOn
		}
		return toggleOff
	})
	selected := ui.NewSignal(ui.Untrack(current))
	follow(selected, current)
	items := []kit.SegmentItem{{Text: locales.ArcUserMenuTogglesOff()}, {Text: locales.ArcUserMenuTogglesOn()}}
	label := locales.ArcUserMenuNotifications()
	controlLabel := func() string {
		if n := note.Get(); n != "" {
			return locales.ArcUserMenuNotifications() + ", " + n
		}
		return locales.ArcUserMenuNotifications()
	}
	a.row(tk, "bell", label, note.Get, func() {
		kit.SegmentedCompact(tk, selected, label, items, kit.CompactOpts{Wide: true, Disabled: func() bool { return note.Get() != "" }}).
			Label(controlLabel).Style(style.AlignSelf(style.Center), style.NoShrink(true)).OnChange(func() {
			a.s.SetNotifications(selected.Peek() == toggleOn)
		})
	})
}
