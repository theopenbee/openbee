package kit

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/theopenbee/openbee/desktop/internal/icons"
	"github.com/theopenbee/openbee/desktop/internal/theme"
)

type SegmentItem struct{ Text, Icon, Tooltip string }

const (
	segmentTrackPadding = 3
	segmentGap          = 2
	segmentPaddingX     = 12
	segmentLabelGap     = 6
	segmentIcon         = 16

	compactTrackHeight   = 26
	compactTrackPadding  = 2
	compactSegment       = 28
	compactSegmentWide   = 42
	compactFontSize      = 12
	compactIcon          = 14
	compactTrackTint     = 0.05
	compactThumbLine     = 0.09
	compactThumbShadow   = 0.08
	compactThumbDark     = 0.2
	compactThumbHairline = 0.5
	compactDisabled      = 0.25
)

type CompactOpts struct {
	Wide     bool
	Disabled func() bool
}

var (
	thumbSlide   = ui.Animate(&ui.Transition{Animation: morph, Position: true, Size: true, Colors: true, Shadow: true})
	compactThumb = compactThumbStyle(theme.Light(), theme.Dark())
)

func compactThumbStyle(l, d theme.Tokens) s.Attr {
	return s.Of(
		s.Background(s.LightDark(l.SurfaceRaised, d.SurfaceRaised.Mix(d.Foreground, compactThumbDark))),
		s.BorderWidth(compactThumbHairline),
		s.BorderColor(s.LightDark(l.Foreground.Alpha(compactThumbLine), s.Transparent)),
		s.Shadow(s.BoxShadow{Y: 1, Blur: 1.5, Color: s.LightDark(l.Foreground.Alpha(compactThumbShadow), s.Transparent)}),
	)
}

func Segmented(tk theme.Tokens, selected *ui.Signal[int], label string, items []SegmentItem) ui.Element {
	parts := ui.SegmentedBase(selected)
	radius := theme.Concentric(theme.RadiusControl, segmentTrackPadding+1)
	track := parts.Group.Label(label).Style(
		s.AlignSelf(s.Start), s.Align(s.Stretch), s.MinWidth(0), s.Padding(segmentTrackPadding), s.Gap(segmentGap),
		s.Radius(theme.RadiusControl), s.Background(tk.SurfaceMuted), s.BorderWidth(1), s.BorderColor(tk.Border),
	)
	track.Children(func() {
		thumb := ui.Box().Style(
			s.Position(s.Absolute), s.Radius(radius), s.Background(tk.Surface), s.BorderWidth(1), s.BorderColor(tk.Border),
			theme.Resting.Constant(), thumbSlide,
		)
		segs := make([]ui.Element, len(items))
		for i, it := range items {
			seg := parts.Segment().Style(
				s.MinHeight(theme.ControlSM), s.PaddingX(segmentPaddingX), s.Justify(s.Center), s.Radius(radius), s.FontSize(bodyFontSize),
				s.FontWeight(s.Weight(mediumWeight)), s.TextColor(tk.TextMuted),
				s.Hover(s.TextColor(tk.Foreground)), s.Pressed(s.TextColor(tk.Foreground)), s.Checked(s.TextColor(tk.Foreground)),
				fastColors,
			)
			segs[i] = seg
			segmentContent(tk, seg, it, segmentIcon, func() {
				ui.Row().Style(s.Gap(segmentLabelGap)).Children(func() { segmentFace(it, segmentIcon) })
			})
		}
		placeThumb(thumb, segs, selected, segmentTrackPadding, segmentGap)
	})
	return track
}

func SegmentedCompact(tk theme.Tokens, selected *ui.Signal[int], label string, items []SegmentItem, o CompactOpts) ui.Element {
	parts := ui.SegmentedBase(selected)
	trackRadius := float32(theme.RadiusInset)
	thumbRadius := theme.Concentric(trackRadius, compactTrackPadding)
	width := float32(compactSegment)
	if o.Wide {
		width = compactSegmentWide
	}
	track := parts.Group.Label(label).Style(
		s.AlignSelf(s.Start), s.Align(s.Stretch), s.MinWidth(0), s.Height(compactTrackHeight),
		s.Padding(compactTrackPadding), s.Radius(trackRadius), s.Background(tk.Foreground.Alpha(compactTrackTint)),
		s.Disabled(s.Opacity(compactDisabled)),
	)
	if o.Disabled != nil {
		track.Disabled(o.Disabled)
	}
	track.Children(func() {
		thumb := ui.Box().Style(s.Position(s.Absolute), s.Radius(thumbRadius), compactThumb, thumbSlide)
		segs := make([]ui.Element, len(items))
		for i, it := range items {
			seg := parts.Segment().Style(
				s.Width(width), s.Shrink(0), s.Justify(s.Center), s.Radius(thumbRadius), s.FontSize(compactFontSize),
				s.FontWeight(s.Weight(mediumWeight)), s.TextColor(tk.TextMuted),
				s.Hover(s.TextColor(tk.TextSecondary)), s.Pressed(s.TextColor(tk.TextSecondary)), s.Checked(s.TextColor(tk.Foreground)),
				fastColors,
			)
			segs[i] = seg
			segmentContent(tk, seg, it, compactIcon, func() { segmentFace(it, compactIcon) })
		}
		placeThumb(thumb, segs, selected, compactTrackPadding, 0)
	})
	return track
}

func segmentContent(tk theme.Tokens, seg ui.Element, it SegmentItem, icon float32, face func()) {
	if it.Text == "" {
		seg.Label(it.Tooltip)
	}
	Tooltip(tk, seg, it.Tooltip)
	seg.Children(face)
}

func segmentFace(it SegmentItem, icon float32) {
	if it.Icon != "" {
		ui.Icon(icons.Get(it.Icon)).Style(s.Width(icon), s.Height(icon))
	}
	if it.Text != "" {
		ui.Text(it.Text).Style(s.SingleLine(true))
	}
}

func placeThumb(thumb ui.Element, segs []ui.Element, selected *ui.Signal[int], pad, gap float32) {
	if len(segs) == 0 {
		thumb.Style(s.Invisible(true))
		return
	}
	sizes := make([]ui.Reader[ui.Size], len(segs))
	for i, seg := range segs {
		sizes[i] = seg.Size()
	}
	chosen := func() int { return min(max(selected.Get(), 0), len(segs)-1) }
	thumb.Style(
		s.Top(pad), s.Bottom(pad),
		s.Left(func() float32 {
			x := pad
			for i := range chosen() {
				x += sizes[i].Get().Width + gap
			}
			return x
		}),
		s.Width(func() float32 { return sizes[chosen()].Get().Width }),
		s.Invisible(func() bool { return sizes[chosen()].Get().Width == 0 }),
	)
}
