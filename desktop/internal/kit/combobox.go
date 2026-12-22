package kit

import (
	"math"
	"slices"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/theopenbee/openbee/desktop/internal/icons"
	"github.com/theopenbee/openbee/desktop/internal/theme"
)

type ComboOption struct {
	Value, Detail string
}

type ComboOpts struct {
	Options   func() []ComboOption
	Help      string
	Loading   func() string
	Failed    func() string
	NoMatches string
	Load      func()
}

const (
	comboDetailGap = 12
	comboStatusGap = 6
	comboSpinner   = 12
)

func Combobox(tk theme.Tokens, value *ui.Signal[string], label, placeholder string, o ComboOpts) *ui.TextInputElement {
	var in *ui.TextInputElement
	ui.Column().Style(s.Gap(fieldGap), s.MinWidth(0)).Children(func() {
		in = comboInput(tk, value, label, placeholder, o)
	})
	return in
}

func comboInput(tk theme.Tokens, value *ui.Signal[string], label, placeholder string, o ComboOpts) *ui.TextInputElement {
	c := ui.Current()
	errText := fieldErr
	options := o.Options
	if options == nil {
		options = func() []ComboOption { return nil }
	}
	var cb *ui.ComboboxParts
	inputShell(tk, ui.Row().Style(s.MinHeight(theme.ControlMD), s.Align(s.Stretch)), errText).Children(func() {
		cb = ui.ComboboxBase(value)
		cb.Input.Placeholder(placeholder)
		editable(cb.Input.Element, label, errText).Style(s.Padding(0, inputPadding, 0, inputPadding), s.Grow(1))
	})
	in := cb.Input
	shown := ui.NewMemoFunc(func() []ComboOption {
		if cb.Filtering() {
			return matchOptions(options(), cb.Filter())
		}
		return options()
	}, slices.Equal)
	fresh := ui.NewSignal(false)
	ui.WatchFunc(value.Get, func(string, string) { fresh.Set(true) }, nil)
	typing := func() bool { return fresh.Get() && cb.Filtering() }
	guessing := func() bool { return typing() && !exactFirst(shown.Get(), value.Get()) }
	picked := func() string {
		if list := shown.Get(); typing() && exactFirst(list, value.Get()) {
			return list[0].Value
		}
		return ""
	}
	in.OnKey(func(k ui.KeyEvent) bool {
		if k.Mods != 0 || !cb.Open() {
			return false
		}
		switch k.Key {
		case ui.KeyDown:
			if guessing() {
				fresh.Set(false)
				return true
			}
			fresh.Set(false)
		case ui.KeyUp:
			fresh.Set(false)
		case ui.KeyEnter:
			if guessing() {
				cb.Close()
			} else if v := ui.Untrack(picked); v != "" {
				in.ReplaceText(0, math.MaxInt, v)
				cb.Close()
				return true
			}
		}
		return false
	})
	if o.Load != nil {
		ui.Watch(cb.Open, func(open, _ bool) {
			if open {
				o.Load()
			}
		})
	}
	popupRadius := theme.Concentric(theme.RadiusPanel, selectPopupPadding)
	itemRadius := theme.Concentric(theme.RadiusControl, selectItemRadiusCut)
	cb.Popup(func(panel ui.Element) {
		floatingPanel(panel, tk, popupRadius).Style(
			s.Padding(selectPopupPadding), s.MaxWidth(func() float32 { return c.Size().Get().Width - selectWindowEdge }),
			s.MaxHeight(selectPopupMaxH), s.Overflow(s.Clip), appear(durationStandard, selectPopupRise, popoverScale),
		)
		ui.ScrollView().Style(s.Shrink(1), s.MinHeight(0)).Children(func() {
			ui.Column().Style(s.Padding(selectViewportPadY, 0, selectViewportPadY, 0)).Children(func() {
				ui.For(shown, func(opt ComboOption) string { return opt.Value }, func(opt ComboOption) {
					comboItem(tk, cb, opt, value, typing, picked, fresh, itemRadius)
				})
			})
		})
	}, ui.Placement{Side: ui.SideBottom, Align: s.Start, Offset: selectOffset})
	status := func() string {
		list := shown.Get()
		if !cb.Open() || len(list) > 0 {
			return ""
		}
		switch {
		case o.Loading != nil && o.Loading() != "":
			return o.Loading()
		case o.Failed != nil && o.Failed() != "":
			return o.Failed()
		case cb.Filtering() && strings.TrimSpace(value.Get()) != "" && len(options()) > 0:
			return o.NoMatches
		}
		return ""
	}
	note := func() string {
		if t := status(); t != "" {
			return t
		}
		return o.Help
	}
	busy := func() bool { return o.Loading != nil && o.Loading() != "" && status() == o.Loading() }
	covered := func() bool { return cb.Open() && len(shown.Get()) > 0 }
	ui.Show(func() bool { return note() != "" }, func() {
		ui.Row().Style(s.Gap(comboStatusGap), s.Align(s.Center), s.MinWidth(0), s.Invisible(covered)).Role(ui.RoleStatus).Children(func() {
			ui.Show(busy, func() { Spinner(tk, comboSpinner) })
			ui.Text(note).Style(s.FontSize(smallFontSize), s.TextColor(tk.TextMuted), s.MinWidth(0))
		})
	})
	return in
}

func comboItem(tk theme.Tokens, cb *ui.ComboboxParts, opt ComboOption, value *ui.Signal[string], typing func() bool, picked func() string, fresh *ui.Signal[bool], radius float32) {
	cb.Item(opt.Value).Style(
		s.MinHeight(selectItemHeight), s.Padding(0, selectItemPadEnd, 0, selectItemPadStart), s.Gap(comboDetailGap),
		s.Align(s.Center), s.Radius(radius), s.FontSize(bodyFontSize), s.TextColor(tk.Foreground),
		s.Background(highlight(tk, false)), s.Checked(s.Background(highlight(tk, true))),
		s.When(typing, s.Checked()), s.When(func() bool { return picked() == opt.Value }, s.Background(highlight(tk, true))), instantColors,
	).OnHover(func(in bool) {
		if in {
			fresh.Set(false)
		}
	}).Children(func() {
		ui.Text(opt.Value).Style(s.SingleLine(true), s.MinWidth(0))
		if opt.Detail != "" && opt.Detail != opt.Value {
			ui.Text(opt.Detail).Style(s.SingleLine(true), s.MinWidth(0), s.MarginStart(s.AutoMargin), s.TextColor(tk.TextMuted))
		}
		ui.Show(func() bool { return value.Get() == opt.Value }, func() {
			ui.Icon(icons.Get("check")).Style(s.Width(selectChevron), s.Height(selectChevron), s.Attach(s.AnchorRight, s.AnchorRight), s.Right(selectIndicatorEnd))
		})
	})
}

func exactFirst(shown []ComboOption, text string) bool {
	return len(shown) > 0 && shown[0].Value == strings.TrimSpace(text)
}

func matchOptions(options []ComboOption, query string) []ComboOption {
	typed := strings.TrimSpace(query)
	q := strings.ToLower(typed)
	if q == "" {
		return options
	}
	var exact, folded, starts, contains []ComboOption
	for _, o := range options {
		value, detail := strings.ToLower(o.Value), strings.ToLower(o.Detail)
		switch {
		case o.Value == typed:
			exact = append(exact, o)
		case value == q:
			folded = append(folded, o)
		case strings.HasPrefix(value, q) || strings.HasPrefix(detail, q):
			starts = append(starts, o)
		case strings.Contains(value, q) || strings.Contains(detail, q):
			contains = append(contains, o)
		}
	}
	return slices.Concat(exact, folded, starts, contains)
}
