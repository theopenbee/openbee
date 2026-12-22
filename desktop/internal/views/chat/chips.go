package chat

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/theopenbee/openbee/desktop/internal/icons"
	"github.com/theopenbee/openbee/desktop/internal/theme"
	"github.com/theopenbee/openbee/desktop/locales"
)

const (
	chipsGap        = 8
	chipsPadTop     = 4
	chipsPadX       = 8
	chipsPadBottom  = 8
	pillMinHeight   = 32
	pillPadY        = 4
	pillPadEnd      = 4
	pillPadStart    = 12
	pillGap         = 8
	pillFont        = 12
	pillName        = 160
	pillNameWide    = 224
	pillRemove      = 24
	pillRemoveGlyph = 16
)

func chips(tk theme.Tokens, cm *composerState, wide func() bool) {
	limit := func() float32 {
		if wide() {
			return pillNameWide
		}
		return pillName
	}
	ui.Row().Style(s.Wrap(true), s.Gap(chipsGap), s.Padding(chipsPadTop, chipsPadX, chipsPadBottom, chipsPadX)).
		Role(ui.RoleList).Label(locales.ChatAttachments()).Children(func() {
		ui.For(cm.files.Get, func(path string) string { return path }, func(path string) {
			pendingChip(tk, cm, path, limit)
		})
	})
}

func pendingChip(tk theme.Tokens, cm *composerState, path string, limit func() float32) {
	name := displayName(path)
	ui.Row().Role(ui.RoleListItem).Style(s.MinHeight(pillMinHeight), s.MinWidth(0), s.MaxWidth(s.Percent(100)),
		s.Align(s.Center), s.Gap(pillGap), s.Padding(pillPadY, pillPadEnd, pillPadY, pillPadStart), s.Radius(theme.RadiusPill),
		s.BorderWidth(1), s.BorderColor(tk.Border), s.Background(tk.SurfaceMuted), s.FontSize(pillFont), s.TextColor(tk.Foreground)).Children(func() {
		ui.Icon(icons.Get(categoryIcons[fileCategory(name)])).Style(s.Width(chipGlyph), s.Height(chipGlyph), s.NoShrink(true), s.TextColor(tk.TextSecondary))
		ui.Text(name).Style(s.SingleLine(true), s.MinWidth(0), s.MaxWidth(limit))
		removeChip(tk, cm, path, name)
	})
}

func removeChip(tk theme.Tokens, cm *composerState, path, name string) {
	ui.ButtonBase().Label(locales.ChatRemoveNamedAttachment(name)).Style(
		s.Width(pillRemove), s.Height(pillRemove), s.NoShrink(true), s.Radius(theme.RadiusPill),
		s.Background(tk.Surface.Alpha(0)), s.TextColor(tk.TextSecondary),
		s.Hover(s.Background(tk.Surface), s.TextColor(tk.Foreground)),
		s.Pressed(s.Background(tk.Surface), s.TextColor(tk.Foreground)), fadeColors,
	).OnClick(func() { cm.removeFile(path) }).Children(func() {
		ui.Icon(icons.Get("x")).Style(s.Width(pillRemoveGlyph), s.Height(pillRemoveGlyph))
	})
}
