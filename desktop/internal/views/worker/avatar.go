package worker

import (
	"cmp"
	"maps"
	"math/rand/v2"
	"slices"
	"strings"
	"time"

	"github.com/egoist/mygo/i18n"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/theopenbee/openbee/desktop/internal/api"
	"github.com/theopenbee/openbee/desktop/internal/icons"
	"github.com/theopenbee/openbee/desktop/internal/kit"
	"github.com/theopenbee/openbee/desktop/internal/l10n"
	"github.com/theopenbee/openbee/desktop/internal/model"
	"github.com/theopenbee/openbee/desktop/internal/store"
	"github.com/theopenbee/openbee/desktop/internal/theme"
	"github.com/theopenbee/openbee/desktop/locales"
)

const (
	avatarFieldGap = 16
	avatarNoteSize = 14
	pickerWidth    = 552
	pickerHeight   = 600
	pickerPad      = 24
	tileRing       = 2
	tileInset      = 2
	tileGap        = 8
	tileFace       = 48
	tileSize       = tileFace + 2*(tileRing+tileInset)
	packHeadSize   = 12
	packHeadTop    = 12
	packHeadBottom = 4
	randomGlyph    = 18
	randomDash     = 1
	pickerOverscan = 2
	packsStale     = 30 * time.Second
)

const (
	packsWaiting = iota
	packsFailed
	packsNone
	packsReady
)

type pickerLine struct {
	index   int
	cols    int
	heading string
	row     model.PickerRow
}

func samePacks(a, b []api.AvatarPack) bool {
	return slices.EqualFunc(a, b, func(x, y api.AvatarPack) bool {
		return x.ID == y.ID && maps.Equal(x.Name, y.Name) && slices.Equal(x.Avatars, y.Avatars)
	})
}

func sameLines(a, b []pickerLine) bool {
	return slices.EqualFunc(a, b, func(x, y pickerLine) bool {
		return x.index == y.index && x.cols == y.cols && x.heading == y.heading &&
			x.row.Heading == y.row.Heading && x.row.Pack == y.row.Pack && slices.Equal(x.row.Tiles, y.row.Tiles)
	})
}

func (p *Panel) avatarField(tk theme.Tokens, es *editState, w func() api.Worker) {
	packs := p.s.Avatars
	mounted := false
	ensure(p.s, func() {
		if !mounted {
			mounted = true
			if !packs.Loading && (packs.Err != nil || packs.Loaded && packs.Stale(packsStale)) {
				packs.Invalidate()
			}
		}
		packs.Ensure()
	})
	filled := ui.NewMemoFunc(store.Get(p.s, func() []api.AvatarPack { return model.FilledPacks(packs.Data) }), samePacks)
	mode := ui.NewMemo(store.Get(p.s, func() int {
		switch {
		case packs.Err != nil && !packs.Loaded:
			return packsFailed
		case !packs.Loaded:
			return packsWaiting
		case len(filled.Get()) == 0:
			return packsNone
		}
		return packsReady
	}))
	id := ui.Untrack(w).ID
	name := ui.NewMemo(func() string { return cmp.Or(strings.TrimSpace(es.name.Get()), w().Name) })
	kit.Field(tk, locales.WorkersFormAvatar(), "", "", func() {
		ui.Row().Style(style.MinWidth(0), style.Align(style.Center), style.Gap(avatarFieldGap)).Children(func() {
			kit.WorkerAvatar(tk, store.Get(p.s, func() kit.AvatarData {
				return kit.AvatarData{ID: id, Name: name.Get(), Image: p.s.AvatarImage(es.avatar.Get())}
			}), kit.AvatarLG, false)
			ui.DynamicOn(mode.Get, func(m int) {
				switch m {
				case packsFailed:
					ui.Text(locales.WorkersFormAvatarLoadError()).Style(style.FontSize(avatarNoteSize), style.TextColor(tk.Danger), style.MinWidth(0))
				case packsNone:
					ui.Text(locales.WorkersFormAvatarNone()).Style(style.FontSize(avatarNoteSize), style.TextColor(tk.TextSecondary), style.MinWidth(0))
				case packsReady:
					kit.Button(tk, locales.WorkersFormAvatarChange(), kit.ButtonOpts{Variant: kit.Secondary, Size: kit.SizeSM}).
						OnClick(func() { es.pickerOpen.Set(true) })
				}
			})
		})
	})
	ui.DynamicOn(name.Get, func(n string) {
		p.avatarPicker(tk, es, id, n, filled)
	})
}

func (p *Panel) avatarPicker(tk theme.Tokens, es *editState, id, name string, packs *ui.Memo[[]api.AvatarPack]) {
	cols := ui.NewMemo(func() int {
		return model.PickerColumns(kit.DialogWidth(pickerWidth)-2*pickerPad, tileSize, tileGap)
	})
	lines := ui.NewMemoFunc(func() []pickerLine {
		filled, n := packs.Get(), cols.Get()
		lang := i18n.Locale()
		rows := model.PickerRows(filled, n)
		out := make([]pickerLine, len(rows))
		for i, row := range rows {
			out[i] = pickerLine{index: i, cols: n, row: row}
			if row.Heading {
				pack := filled[row.Pack]
				out[i].heading = cmp.Or(l10n.Localized(pack.Name, lang), pack.ID)
			}
		}
		return out
	}, sameLines)
	choose := func(ref string) {
		es.avatar.Set(ref)
		es.pickerOpen.Set(false)
	}
	random := func() {
		used := model.UsedAvatars(p.s.Workers.Data, id)
		if current := es.avatar.Peek(); current != "" {
			used[current] = true
		}
		choose(model.RandomAvatar(packs.Peek(), used, rand.IntN))
	}
	kit.Dialog(tk, es.pickerOpen, kit.DialogOpts{
		Title:       locales.WorkersFormAvatarDialogTitle(),
		Description: locales.WorkersFormAvatarDialogDescription(name),
		Width:       pickerWidth,
		Height:      pickerHeight,
		Flush:       true,
	}, func() {
		ensure(p.s, p.s.Workers.Ensure)
		list := ui.List(lines, func(l pickerLine) int { return l.index }, func(l pickerLine, _ ui.ListRow) {
			if l.row.Heading {
				ui.Text(l.heading).Style(style.FontSize(packHeadSize), style.FontWeight(style.Weight(mediumWeight)), style.TextColor(tk.TextSecondary), style.Padding(packHeadTop, 0, packHeadBottom, 0)).Role(ui.RoleHeading).Level(3)
				return
			}
			ui.Row().Style(style.MinWidth(0), style.Gap(tileGap), style.Padding(tileGap/2, 0, tileGap/2, 0)).Children(func() {
				for _, tile := range l.row.Tiles {
					ui.Box().Style(style.Grow(1), style.Basis(0), style.MinWidth(0), style.Align(style.Center), style.Justify(style.Center)).Children(func() {
						if tile.Kind == model.TileRandom {
							randomTile(tk, random)
							return
						}
						p.avatarTile(tk, es, id, name, tile.Ref, choose)
					})
				}
				for range l.cols - len(l.row.Tiles) {
					ui.Box().Style(style.Grow(1), style.Basis(0), style.MinWidth(0))
				}
			})
		}).Overscan(pickerOverscan).Label(locales.WorkersFormAvatarDialogTitle()).
			Style(style.Grow(1), style.MinHeight(0), style.Padding(0, pickerPad), style.Margin(pickerPad-tileGap/2, 0))
		list.ScrollTo(max(0, model.PickerRowOf(rowsOf(lines.Peek()), es.avatar.Peek())), style.Center)
	})
}

func rowsOf(lines []pickerLine) []model.PickerRow {
	rows := make([]model.PickerRow, len(lines))
	for i, l := range lines {
		rows[i] = l.row
	}
	return rows
}

func (p *Panel) avatarTile(tk theme.Tokens, es *editState, id, name, ref string, choose func(ref string)) {
	label := locales.WorkersFormAvatarDefault()
	if ref != "" {
		label = locales.WorkersFormAvatarOption(model.AvatarLabel(ref))
	}
	b := ui.ButtonBase().Label(label).Role(ui.RoleRadio).Checked(func() bool { return es.avatar.Get() == ref }).Style(
		style.Width(tileSize), style.Height(tileSize), style.NoShrink(true), style.Align(style.Center), style.Justify(style.Center), style.Radius(theme.RadiusPill),
		style.BorderWidth(tileRing), style.BorderColor(tk.BorderStrong.Alpha(0)),
		style.Hover(style.BorderColor(tk.BorderStrong)), style.Pressed(style.BorderColor(tk.BorderStrong)), style.Checked(style.BorderColor(tk.Foreground)),
		fastColors,
	)
	b.OnClick(func() { choose(ref) }).Children(func() {
		kit.WorkerAvatar(tk, store.Get(p.s, func() kit.AvatarData {
			return kit.AvatarData{ID: id, Name: name, Image: p.s.AvatarImage(ref)}
		}), kit.AvatarLG, false)
	})
	kit.Tooltip(tk, b, label)
}

func randomTile(tk theme.Tokens, random func()) {
	label := locales.WorkersFormAvatarRandom()
	b := ui.ButtonBase().Label(label).Style(
		style.Width(tileSize), style.Height(tileSize), style.NoShrink(true), style.Align(style.Center), style.Justify(style.Center), style.Radius(theme.RadiusPill),
		style.BorderWidth(tileRing), style.BorderColor(tk.BorderStrong.Alpha(0)),
		style.Hover(style.BorderColor(tk.BorderStrong)), style.Pressed(style.BorderColor(tk.BorderStrong)),
		fastColors,
	)
	b.OnClick(random).Children(func() {
		ui.Box().Style(style.Width(tileFace), style.Height(tileFace), style.Align(style.Center), style.Justify(style.Center), style.Radius(theme.RadiusPill), style.BorderWidth(randomDash), style.BorderColor(tk.BorderStrong), style.BorderStyle(style.Dashed), style.TextColor(tk.TextSecondary)).Children(func() {
			ui.Icon(icons.Get("shuffle")).Style(style.Width(randomGlyph), style.Height(randomGlyph))
		})
	})
	kit.Tooltip(tk, b, label)
}
