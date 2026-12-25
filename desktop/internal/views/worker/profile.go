package worker

import (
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
	headerGap      = 16
	identityGap    = 6
	nameSize       = 18
	engineGlyph    = 14
	engineGap      = 6
	menuGlyph      = 16
	menuWidth      = 192
	menuItemHeight = 36
	menuItemPadX   = 11
	menuItemGap    = 10
	menuItemInset  = 6
	dangerTint     = 0.08
	skeletonFace   = 48
	skeletonGap    = 8
	skeletonBlocks = 12
	nameBarW       = 128
	nameBarH       = 20
	engineBarW     = 160
	engineBarH     = 16
	lineBarH       = 16
	controlBarW    = 256
	controlBarH    = 40
	smallBlockH    = 96
	largeBlockH    = 160
)

type engineBadge struct {
	icon, label string
}

func (p *Panel) profileEngine(w api.Worker) engineBadge {
	installed := p.installed()
	engine, modelName := model.ProfileEngine(w, p.systemEngine(), model.EngineIDs(installed))
	return badgeOf(installed, engine, modelName)
}

func badgeOf(installed []api.EngineInfo, engine, modelName string) engineBadge {
	if engine == "" {
		return engineBadge{}
	}
	info := model.FindEngine(installed, engine)
	return engineBadge{icon: info.Icon, label: model.EngineLabel(l10n.EngineName(info), modelName)}
}

type profileParts struct {
	avatar      func()
	name        func() string
	badge       func() engineBadge
	description func() string
	actions     func()
}

func profileHeader(tk theme.Tokens, parts profileParts) {
	ui.Column().Style(style.MinWidth(0), style.Gap(headerGap)).Children(func() {
		ui.Row().Style(style.MinWidth(0), style.Align(style.Center), style.Gap(headerGap)).Children(func() {
			parts.avatar()
			ui.Column().Style(style.Grow(1), style.MinWidth(0), style.Gap(identityGap)).Children(func() {
				ui.Text(parts.name).Style(style.FontSize(nameSize), style.FontWeight(style.Weight(mediumWeight)), style.SingleLine(true), style.MaxWidth(style.Percent(100))).
					Role(ui.RoleHeading).Level(3)
				ui.DynamicOn(parts.badge, func(b engineBadge) {
					if b.label != "" {
						engineLine(tk, b.icon, b.label)
					}
				})
			})
		})
		ui.Text(parts.description).Style(style.TextColor(tk.TextSecondary))
		ui.Row().Style(style.Wrap(true), style.Align(style.Center), style.Gap(buttonsGap)).Children(parts.actions)
	})
}

func editButton(tk theme.Tokens, editing *ui.Signal[bool]) {
	kit.Button(tk, locales.WorkerDetailEditInfo(), kit.ButtonOpts{Variant: kit.Secondary, Size: kit.SizeSM, Icon: "pencil", Disabled: editing.Get}).
		OnClick(func() { editing.Set(true) })
}

func (p *Panel) header(tk theme.Tokens, st *panelState, w func() api.Worker) {
	profileHeader(tk, profileParts{
		avatar: func() {
			kit.WorkerAvatar(tk, func() kit.AvatarData {
				x := w()
				return kit.AvatarData{ID: x.ID, Name: x.Name, Status: x.Status, Image: p.s.AvatarImage(x.Avatar)}
			}, kit.AvatarLG, true)
		},
		name:  func() string { return w().Name },
		badge: store.Get(p.s, func() engineBadge { return p.profileEngine(w()) }),
		description: func() string {
			if description := w().Description; description != "" {
				return description
			}
			return locales.CommonNoDescription()
		},
		actions: func() {
			editButton(tk, st.editing)
			p.moreMenu(tk, st, w)
		},
	})
}

func engineLine(tk theme.Tokens, icon, name string) {
	ui.Row().Style(style.MinWidth(0), style.Align(style.Center), style.Gap(engineGap), style.TextColor(tk.TextSecondary)).Children(func() {
		ui.Icon(icons.Engine(icon)).Style(style.Width(engineGlyph), style.Height(engineGlyph), style.NoShrink(true))
		ui.Text(name).Style(style.SingleLine(true), style.MinWidth(0))
	})
}

func (p *Panel) moreMenu(tk theme.Tokens, st *panelState, w func() api.Worker) {
	b := ui.ButtonBase().Label(func() string { return locales.WorkersRowActions(w().Name) }).Role(ui.RoleMenuButton).Expanded(st.menuOpen).
		Style(
			style.Width(theme.ControlSM), style.Height(theme.ControlSM), style.Align(style.Center), style.Justify(style.Center), style.Radius(theme.RadiusControl),
			style.Background(tk.SurfaceMuted.Alpha(0)), style.TextColor(tk.TextSecondary),
			style.When(st.menuOpen, style.Background(tk.SurfaceMuted)),
			style.Hover(style.Background(tk.SurfaceMuted), style.TextColor(tk.Foreground)),
			style.Pressed(style.Background(tk.SurfaceMuted), style.TextColor(tk.Foreground)),
			fastColors,
		)
	b.OnClick(func() { st.menuOpen.Set(!st.menuOpen.Peek()) }).Children(func() {
		ui.Icon(icons.Get("ellipsis")).Style(style.Width(menuGlyph), style.Height(menuGlyph))
	})
	tint := tk.SurfaceRaised.Mix(tk.Danger, dangerTint)
	kit.Popover(tk, b, st.menuOpen, menuWidth, func() {
		ui.Column().FocusGroup(ui.Vertical).Role(ui.RoleMenu).Children(func() {
			item := ui.ButtonBase().Label(locales.WorkersDeleteWorker()).Role(ui.RoleMenuItem).Style(
				style.MinHeight(menuItemHeight), style.Padding(0, menuItemPadX, 0, menuItemPadX), style.Gap(menuItemGap), style.Align(style.Center), style.Justify(style.Start),
				style.Radius(theme.Concentric(theme.RadiusPanel, menuItemInset)), style.TextColor(tk.Danger),
				style.Background(tint.Alpha(0)), style.Hover(style.Background(tint)), style.Pressed(style.Background(tint)), style.FocusVisible(style.Background(tint)),
				fastColors,
			)
			item.FocusRing(false).OnClick(func() {
				st.menuOpen.Set(false)
				st.del.show(w())
			}).Children(func() {
				ui.Icon(icons.Get("trash-2")).Style(style.Width(menuGlyph), style.Height(menuGlyph), style.NoShrink(true))
				ui.Text(locales.WorkersDeleteWorker()).Style(style.SingleLine(true))
			})
		})
	})
}

func skeleton(tk theme.Tokens) {
	ui.Column().Style(style.MinWidth(0), style.Gap(sectionGap)).Children(func() {
		ui.Row().Style(style.Align(style.Center), style.Gap(headerGap)).Children(func() {
			kit.SkeletonCircle(tk, skeletonFace)
			ui.Column().Style(style.Grow(1), style.Gap(skeletonGap)).Children(func() {
				kit.SkeletonBar(tk, nameBarW, nameBarH)
				kit.SkeletonBar(tk, engineBarW, engineBarH)
			})
		})
		kit.SkeletonBar(tk, 0, lineBarH)
		kit.SkeletonBar(tk, controlBarW, controlBarH)
		ui.Column().Style(style.Gap(skeletonBlocks)).Children(func() {
			kit.SkeletonBar(tk, 0, smallBlockH).Style(style.Radius(theme.RadiusInset))
			kit.SkeletonBar(tk, 0, largeBlockH).Style(style.Radius(theme.RadiusInset))
		})
	})
}
