package chat

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/theopenbee/openbee/desktop/internal/kit"
	"github.com/theopenbee/openbee/desktop/internal/theme"
	"github.com/theopenbee/openbee/desktop/locales"
)

const (
	linkBoxMaxHeight = 128
	linkBoxPadding   = 12
	linkActionsGap   = 8
	linkActionsTop   = 16
)

type linkState struct {
	open *ui.Signal[bool]
	url  *ui.Signal[string]
}

func newLinkState() linkState {
	return linkState{open: ui.NewSignal(false), url: ui.NewSignal("")}
}

func (v *View) showLink(url string) {
	v.link.url.Set(url)
	v.link.open.Set(true)
}

func (v *View) linkDialog(tk theme.Tokens) {
	c := ui.Current()
	l := v.link
	safe := func() bool { return ui.SafeToOpen(l.url.Get()) }
	kit.Dialog(tk, l.open, kit.DialogOpts{Title: locales.ChatLinkTitle(), Description: locales.ChatLinkDescription()}, func() {
		ui.ScrollView().Style(s.MaxHeight(linkBoxMaxHeight), s.Radius(theme.RadiusInset), s.Background(tk.SurfaceMuted)).Children(func() {
			ui.Text(l.url).Style(s.Font(theme.FontMono), s.FontSize(bodySize), s.TextColor(tk.Foreground), s.Padding(linkBoxPadding)).Selectable()
		})
		ui.Row().Style(s.Gap(linkActionsGap), s.Margin(linkActionsTop, 0, 0, 0)).Children(func() {
			kit.CopyButton(tk, l.url, locales.ChatLinkCopy()).Style(s.Grow(1), s.Justify(s.Center))
			kit.Button(tk, locales.ChatLinkOpen(), kit.ButtonOpts{Variant: kit.Primary, Icon: "external-link", Disabled: kit.Not(safe)}).Style(s.Grow(1)).
				OnClick(func() {
					url := l.url.Peek()
					if !ui.SafeToOpen(url) {
						return
					}
					c.OpenURL(url)
					l.open.Set(false)
				})
		})
	})
}
