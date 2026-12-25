package kit_test

import (
	"image"
	"image/color"
	"strconv"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/theopenbee/openbee/desktop/internal/kit"
	"github.com/theopenbee/openbee/desktop/internal/model"
	"github.com/theopenbee/openbee/desktop/internal/theme"
	"github.com/theopenbee/openbee/desktop/locales"
)

func distinctColorIDs(t *testing.T) (string, string) {
	t.Helper()
	first := "worker-0"
	for i := 1; i < 64; i++ {
		id := "worker-" + strconv.Itoa(i)
		if model.AvatarIndex(id) != model.AvatarIndex(first) {
			return first, id
		}
	}
	t.Fatal("no two ids with different avatar colours")
	return "", ""
}

func near(got color.RGBA, want s.Color) bool {
	diff := func(a, b uint8) int {
		if a > b {
			return int(a - b)
		}
		return int(b - a)
	}
	return diff(got.R, want.R) <= 3 && diff(got.G, want.G) <= 3 && diff(got.B, want.B) <= 3
}

func avatar(id, name, status string, img ui.ImageSource) func() kit.AvatarData {
	return func() kit.AvatarData { return kit.AvatarData{ID: id, Name: name, Status: status, Image: img} }
}

func TestWorkerAvatarStableColor(t *testing.T) {
	first, second := distinctColorIDs(t)
	tt := newTester(400, 200, func(tk theme.Tokens) {
		ui.Row().Style(s.Gap(16)).Children(func() {
			kit.WorkerAvatar(tk, avatar(first, "Ada Lovelace", "idle", nil), kit.AvatarXL, false)
			kit.WorkerAvatar(tk, avatar(second, "grace_hopper", "idle", nil), kit.AvatarXL, false)
			kit.InitialsAvatar(tk, "Telegram", kit.AvatarXL)
		})
	})
	tk := theme.Light()
	img := tt.Image()
	a, b := img.RGBAAt(68, 50), img.RGBAAt(172, 50)
	if !near(a, tk.Avatars[model.AvatarIndex(first)]) {
		t.Errorf("avatar of %q is %v, want %+v", first, a, tk.Avatars[model.AvatarIndex(first)])
	}
	if !near(b, tk.Avatars[model.AvatarIndex(second)]) {
		t.Errorf("avatar of %q is %v, want %+v", second, b, tk.Avatars[model.AvatarIndex(second)])
	}
	if a == b {
		t.Errorf("ids %q and %q render the same background %v", first, second, a)
	}
	if !tt.HasText("T") {
		t.Error("initials avatar does not show the first letter of the name")
	}
}

func TestWorkerAvatarFollowsItsData(t *testing.T) {
	data := ui.NewSignalFunc(kit.AvatarData{ID: "w-1", Name: "Ada Lovelace", Status: "idle"}, func(a, b kit.AvatarData) bool { return a == b })
	tt := newTester(200, 200, func(tk theme.Tokens) {
		kit.WorkerAvatar(tk, data.Get, kit.AvatarXL, true)
	})
	idle := string(tt.Image().Pix)
	data.Set(kit.AvatarData{ID: "w-1", Name: "Grace Hopper", Status: "idle"})
	tt.Frame()
	if string(tt.Image().Pix) != idle {
		t.Error("renaming a worker changed their portrait")
	}
	data.Set(kit.AvatarData{ID: "w-1", Name: "Grace Hopper", Status: "working"})
	tt.Frame()
	working := string(tt.Image().Pix)
	if working == idle {
		t.Error("working face matches idle face")
	}
	if r, ok := tt.Find(locales.StatusesWorking()); !ok || r.W != 88 || r.H != 88 {
		t.Errorf("the status label should cover the whole avatar, got %+v", r)
	}
	data.Set(kit.AvatarData{ID: "w-1", Name: "Grace Hopper", Status: "error"})
	tt.Frame()
	if failed := string(tt.Image().Pix); failed == working || failed == idle {
		t.Error("missing error expression")
	}
}

func solidBitmap(w, h int, fill color.RGBA) *ui.Bitmap {
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for i := 0; i < len(img.Pix); i += 4 {
		img.Pix[i], img.Pix[i+1], img.Pix[i+2], img.Pix[i+3] = fill.R, fill.G, fill.B, fill.A
	}
	return ui.NewBitmap(img)
}

func TestWorkerAvatarShowsTheImageInACircle(t *testing.T) {
	const pad, d = 24, 88
	red := color.RGBA{R: 220, G: 30, B: 40, A: 255}
	pic := solidBitmap(64, 64, red)
	status := ui.NewSignal("working")
	tt := newTester(200, 200, func(tk theme.Tokens) {
		kit.WorkerAvatar(tk, func() kit.AvatarData {
			return kit.AvatarData{ID: "w-1", Name: "Ada Lovelace", Status: status.Get(), Image: pic}
		}, kit.AvatarXL, true)
	})
	tk := theme.Light()
	if tt.HasText("AL") {
		t.Error("an avatar with an image still shows the initials")
	}
	if _, ok := tt.Find(locales.StatusesWorking()); !ok {
		t.Error("an avatar with an image lost its status label")
	}
	img := tt.Image()
	center := pad + d/2
	if got := img.RGBAAt(center, center); !near(got, s.RGB(220, 30, 40)) {
		t.Errorf("avatar centre is %v, want the image's red", got)
	}
	if got := img.RGBAAt(pad+2, pad+2); near(got, s.RGB(220, 30, 40)) {
		t.Errorf("avatar corner is %v, want the image clipped to the circle", got)
	}
	if got := img.RGBAAt(pad+2, pad+2); !near(got, tk.Background) && !near(got, tk.Surface) {
		t.Errorf("avatar corner is %v, want the page behind the circle", got)
	}
	for _, tc := range []struct {
		status string
		color  s.Color
	}{{"working", tk.TextSecondary}, {"error", tk.Danger}, {"idle", tk.Background}} {
		status.Set(tc.status)
		tt.Frame()
		if got := tt.Image().RGBAAt(center, pad-1); !near(got, tc.color) {
			t.Errorf("%s image border is %v, want %v", tc.status, got, tc.color)
		}
	}
}

const squareLogo = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24"><path fill="currentColor" d="M0 0h24v24H0z"/></svg>`

func TestPluginAvatarDrawsTheLogo(t *testing.T) {
	const pad, d, glyph = 24, 88, 50
	tt := newTester(200, 200, func(tk theme.Tokens) {
		kit.PluginAvatar(tk, "Telegram", squareLogo, kit.AvatarXL)
	})
	tk := theme.Light()
	if tt.HasText("T") {
		t.Error("plugin avatar with a logo shows initials")
	}
	img := tt.Image()
	center := pad + d/2
	if got := img.RGBAAt(center, center); !near(got, tk.Foreground) {
		t.Errorf("logo centre is %v, want the foreground %+v", got, tk.Foreground)
	}
	if got := img.RGBAAt(pad+(d-glyph)/2-4, center); !near(got, tk.SurfaceMuted) {
		t.Errorf("avatar beside the logo is %v, want SurfaceMuted %+v", got, tk.SurfaceMuted)
	}
	inked := 0
	for x := pad; x < pad+d; x++ {
		if near(img.RGBAAt(x, center), tk.Foreground) {
			inked++
		}
	}
	if inked < glyph-2 || inked > glyph+2 {
		t.Errorf("logo is %dpx wide, want about %dpx", inked, glyph)
	}
	left := 0
	for x := pad; x < center; x++ {
		if near(img.RGBAAt(x, center), tk.Foreground) {
			left++
		}
	}
	right := inked - left
	if left-right > 1 || right-left > 1 {
		t.Errorf("logo is off centre: %dpx left of the middle, %dpx right", left, right)
	}
}

func TestPluginAvatarFallsBackToInitials(t *testing.T) {
	for _, icon := range []string{"", "<svg", "not svg"} {
		tt := newTester(200, 120, func(tk theme.Tokens) {
			kit.PluginAvatar(tk, "Telegram Bot", icon, kit.AvatarMD)
		})
		if !tt.HasText("TB") {
			t.Errorf("plugin avatar with icon %q does not show the initials", icon)
		}
	}
}

func TestAvatarStatusLabels(t *testing.T) {
	tt := newTester(400, 200, func(tk theme.Tokens) {
		ui.Row().Style(s.Gap(16)).Children(func() {
			kit.WorkerAvatar(tk, avatar("a", "Ada", "working", nil), kit.AvatarMD, true)
			kit.WorkerAvatar(tk, avatar("b", "Bob", "paused", nil), kit.AvatarMD, true)
			kit.WorkerAvatar(tk, avatar("c", "Cy", "error", nil), kit.AvatarMD, false)
		})
	})
	if _, ok := tt.Find(locales.StatusesWorking()); !ok {
		t.Error("working face has no status label")
	}
	if _, ok := tt.Find(locales.StatusesError()); ok {
		t.Error("decorative avatar exposes a status label")
	}
	before := string(tt.Image().Pix)
	tt.Advance(300 * time.Millisecond)
	if string(tt.Image().Pix) != before {
		t.Error("the avatar moved with reduced motion enabled")
	}
}

func TestDialogEscapeCloses(t *testing.T) {
	open := ui.NewSignal(true)
	tt := newTester(800, 600, func(tk theme.Tokens) {
		kit.Dialog(tk, open, kit.DialogOpts{Title: "Rename worker", Description: "Pick a new name."}, func() {
			ui.Text("Dialog body")
		})
	})
	if !tt.HasText("Rename worker") || !tt.HasText("Pick a new name.") || !tt.HasText("Dialog body") {
		t.Fatal("dialog texts missing")
	}
	tt.Key(0, ui.KeyEscape)
	if open.Peek() {
		t.Fatal("Escape left the dialog open")
	}
	tt.Frame()
	if tt.HasText("Dialog body") {
		t.Error("closed dialog still shows")
	}
	open.Set(true)
	tt.Frame()
	if err := tt.Click(locales.ArcDialogClose()); err != nil {
		t.Fatal(err)
	}
	if open.Peek() {
		t.Error("close button left the dialog open")
	}
}

func TestDialogFlushFillsTheFixedHeight(t *testing.T) {
	for _, tc := range []struct{ window, want float32 }{{700, 500}, {400, 368}} {
		open := ui.NewSignal(true)
		tt := newTester(900, tc.window, func(tk theme.Tokens) {
			kit.Dialog(tk, open, kit.DialogOpts{Title: "Settings", Width: 600, Height: 500, Flush: true}, func() {
				ui.Row().Style(s.Grow(1), s.Align(s.Stretch)).Children(func() {
					ui.Column().Style(s.Width(120)).Children(func() { ui.Text("Nav") })
					ui.Column().Style(s.Grow(1)).Children(func() { ui.Text("Body") })
				})
			})
		})
		settle(tt)
		panel := mustFind(t, tt, "Settings")
		if got := panel.H; got < tc.want-1 || got > tc.want+1 {
			t.Errorf("window %v: panel height = %v, want %v", tc.window, got, tc.want)
		}
		nav, body := mustFind(t, tt, "Nav"), mustFind(t, tt, "Body")
		if nav.Y != body.Y || body.X < nav.X+nav.W-1 {
			t.Errorf("window %v: flush body is not laid out as a row: nav %+v, body %+v", tc.window, nav, body)
		}
		if nav.X-panel.X > 4 {
			t.Errorf("window %v: flush body is padded: nav starts %v from the panel edge", tc.window, nav.X-panel.X)
		}
	}
}

func TestDialogClearsWindowControls(t *testing.T) {
	const controlsHeight, controlsLeft, inset = 28, 70, 16
	for _, window := range []float32{500, 900} {
		open := ui.NewSignal(true)
		tt := newTester(900, window, func(tk theme.Tokens) {
			kit.Dialog(tk, open, kit.DialogOpts{Title: "Settings", Width: 1152, Height: 832, Flush: true}, func() {
				ui.Text("Body")
			})
		})
		tt.SetTitleBar(ui.TitleBar{Height: controlsHeight, Left: controlsLeft})
		settle(tt)
		panel := mustFind(t, tt, "Settings")
		if panel.X >= controlsLeft {
			t.Fatalf("window %v: panel at x=%v, want it under the %v px of window controls for this test", window, panel.X, controlsLeft)
		}
		if panel.Y < controlsHeight+inset-1 {
			t.Errorf("window %v: panel top at y=%v, want it %v px below the %v px of window controls", window, panel.Y, inset, controlsHeight)
		}
		if bottom := panel.Y + panel.H; bottom > window-inset+1 {
			t.Errorf("window %v: panel bottom at y=%v, want it %v px above the window bottom %v", window, bottom, inset, window)
		}
	}
}

func mustFind(t *testing.T, tt *ui.Tester, text string) ui.Rect {
	t.Helper()
	r, ok := tt.Find(text)
	if !ok {
		t.Fatalf("no %q; texts %q", text, tt.Texts())
	}
	return r
}

func TestDialogLockedIgnoresEscape(t *testing.T) {
	open := ui.NewSignal(true)
	tt := newTester(800, 600, func(tk theme.Tokens) {
		kit.Dialog(tk, open, kit.DialogOpts{Title: "Saving", Locked: kit.Flag(true)}, func() {
			ui.Text("Please wait")
		})
	})
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if !open.Peek() || !tt.HasText("Please wait") {
		t.Fatal("Escape closed a locked dialog")
	}
	tt.ClickAt(ui.Point{X: 10, Y: 10})
	tt.Frame()
	if !open.Peek() {
		t.Fatal("clicking outside closed a locked dialog")
	}
	if err := tt.Click(locales.ArcDialogClose()); err != nil {
		t.Fatal(err)
	}
	if !open.Peek() {
		t.Error("close button closed a locked dialog")
	}
}

func TestDrawerOutsideClickCloses(t *testing.T) {
	open := ui.NewSignal(true)
	tt := newTester(900, 600, func(tk theme.Tokens) {
		kit.Drawer(tk, open, "Worker", 320, func() {
			ui.Text("Drawer body")
		})
	})
	settle(tt)
	if !tt.HasText("Worker") || !tt.HasText("Drawer body") {
		t.Fatal("drawer texts missing")
	}
	if r, _ := tt.Find("Worker"); r.X != 900-320 || r.W != 320 || r.H != 600 {
		t.Errorf("drawer panel = %+v, want the right 320 DIPs at full height", r)
	}
	tt.ClickAt(ui.Point{X: 100, Y: 300})
	if open.Peek() {
		t.Fatal("clicking outside left the drawer open")
	}
	open.Set(true)
	tt.Frame()
	tt.Key(0, ui.KeyEscape)
	if open.Peek() {
		t.Error("Escape left the drawer open")
	}
	open.Set(true)
	tt.Resize(250, 600)
	settle(tt)
	if r, _ := tt.Find("Worker"); r.X != 0 || r.W != 250 {
		t.Errorf("drawer in a 250 DIP window = %+v, want the whole width", r)
	}
}

func TestSegmentedChanges(t *testing.T) {
	selected, changes := ui.NewSignal(0), 0
	items := []kit.SegmentItem{{Text: "Day"}, {Text: "Week"}, {Icon: "settings", Tooltip: "Custom"}}
	tt := newTester(500, 200, func(tk theme.Tokens) {
		kit.Segmented(tk, selected, "Period", items).OnChange(func() { changes++ })
	})
	if err := tt.Click("Week"); err != nil {
		t.Fatal(err)
	}
	if selected.Peek() != 1 {
		t.Errorf("selected = %d, want 1", selected.Peek())
	}
	if err := tt.Click("Custom"); err != nil {
		t.Fatal(err)
	}
	if selected.Peek() != 2 {
		t.Errorf("selected after the icon segment = %d, want 2", selected.Peek())
	}
	if changes != 2 {
		t.Errorf("changes = %d, want 2", changes)
	}
}

func TestSegmentedThumbFollowsTheChoice(t *testing.T) {
	selected := ui.NewSignal(0)
	items := []kit.SegmentItem{{Text: "Day"}, {Text: "Fortnight"}}
	tt := newTester(500, 200, func(tk theme.Tokens) {
		kit.Segmented(tk, selected, "Period", items)
	})
	settle(tt)
	tk := theme.Light()
	under := func(text string) color.RGBA {
		r := mustFind(t, tt, text)
		return tt.Image().RGBAAt(int(r.X)-4, int(r.Y+r.H/2))
	}
	if got := under("Day"); !near(got, tk.Surface) {
		t.Errorf("beside the chosen segment = %v, want the thumb's surface %+v", got, tk.Surface)
	}
	if got := under("Fortnight"); !near(got, tk.SurfaceMuted) {
		t.Errorf("beside the other segment = %v, want the track %+v", got, tk.SurfaceMuted)
	}
	if err := tt.Click("Fortnight"); err != nil {
		t.Fatal(err)
	}
	settle(tt)
	if got := under("Fortnight"); !near(got, tk.Surface) {
		t.Errorf("beside the newly chosen segment = %v, want the thumb's surface %+v", got, tk.Surface)
	}
	if got := under("Day"); !near(got, tk.SurfaceMuted) {
		t.Errorf("beside the segment left = %v, want the track %+v", got, tk.SurfaceMuted)
	}
}

func TestSegmentedCompactIsCompact(t *testing.T) {
	selected, wide := ui.NewSignal(0), ui.NewSignal(0)
	tt := newTester(500, 200, func(tk theme.Tokens) {
		kit.SegmentedCompact(tk, selected, "Theme", []kit.SegmentItem{{Icon: "sun", Tooltip: "Light"}, {Icon: "moon", Tooltip: "Dark"}, {Icon: "monitor", Tooltip: "System"}}, kit.CompactOpts{})
		kit.SegmentedCompact(tk, wide, "Toggle", []kit.SegmentItem{{Text: "Off"}, {Text: "On"}}, kit.CompactOpts{Wide: true})
	})
	settle(tt)
	icons, ok := tt.Find("Theme")
	toggle, okWide := tt.Find("Toggle")
	if !ok || !okWide {
		t.Fatalf("tracks missing; texts %q", tt.Texts())
	}
	if icons.H != 26 || toggle.H != 26 {
		t.Errorf("track heights = %v and %v, want 26", icons.H, toggle.H)
	}
	if want := float32(3*28 + 4); icons.W != want {
		t.Errorf("icon track width = %v, want %v", icons.W, want)
	}
	if want := float32(2*42 + 4); toggle.W != want {
		t.Errorf("wide track width = %v, want %v", toggle.W, want)
	}
	if err := tt.Click("On"); err != nil {
		t.Fatal(err)
	}
	if wide.Peek() != 1 {
		t.Errorf("selected = %d, want 1", wide.Peek())
	}
}

func TestSegmentedCompactCentersEachFace(t *testing.T) {
	selected, wide := ui.NewSignal(0), ui.NewSignal(1)
	tt := newTester(500, 200, func(tk theme.Tokens) {
		kit.SegmentedCompact(tk, selected, "Language", []kit.SegmentItem{{Text: "EN"}, {Text: "ZH"}}, kit.CompactOpts{})
		kit.SegmentedCompact(tk, wide, "Toggle", []kit.SegmentItem{{Text: "Off"}, {Text: "On"}}, kit.CompactOpts{Wide: true})
	})
	settle(tt)
	check := func(track string, width float32, faces ...string) {
		tr := mustFind(t, tt, track)
		for i, face := range faces {
			r := mustFind(t, tt, face)
			want := tr.X + 2 + width*float32(i) + width/2
			if got := r.X + r.W/2; got < want-1 || got > want+1 {
				t.Errorf("%s face %q centre x = %v, want %v", track, face, got, want)
			}
		}
	}
	check("Language", 28, "EN", "ZH")
	check("Toggle", 42, "Off", "On")
}

func TestSegmentedCompactDisabledIgnoresClicks(t *testing.T) {
	selected := ui.NewSignal(0)
	tt := newTester(500, 200, func(tk theme.Tokens) {
		kit.SegmentedCompact(tk, selected, "Toggle", []kit.SegmentItem{{Text: "Off"}, {Text: "On"}}, kit.CompactOpts{Wide: true, Disabled: kit.Flag(true)})
	})
	_ = tt.Click("On")
	if selected.Peek() != 0 {
		t.Errorf("disabled control changed to %d", selected.Peek())
	}
}

func TestTabsChange(t *testing.T) {
	selected := ui.NewSignal(0)
	tt := newTester(500, 200, func(tk theme.Tokens) {
		kit.Tabs(tk, selected, "Worker", []string{"Profile", "Edit", "Env"})
	})
	if err := tt.Click("Env"); err != nil {
		t.Fatal(err)
	}
	if selected.Peek() != 2 {
		t.Errorf("selected = %d, want 2", selected.Peek())
	}
}

func TestCompactTabsFitTheirLabels(t *testing.T) {
	wide, compact := ui.NewSignal(0), ui.NewSignal(0)
	items := []string{"Constraints", "Permissions", "Env"}
	tt := newTester(800, 300, func(tk theme.Tokens) {
		kit.Tabs(tk, wide, "Wide tabs", items)
		kit.CompactTabs(tk, compact, "Compact tabs", items)
	})
	settle(tt)
	wideBox, _ := tt.Find("Wide tabs")
	compactBox, ok := tt.Find("Compact tabs")
	if !ok || compactBox.W >= wideBox.W {
		t.Fatalf("compact tabs width = %v, want narrower than the regular %v", compactBox.W, wideBox.W)
	}
	tt.ClickAt(ui.Point{X: compactBox.X + compactBox.W - 12, Y: compactBox.Y + compactBox.H/2})
	if compact.Peek() != 2 || wide.Peek() != 0 {
		t.Errorf("selected = compact %d wide %d, want compact 2 wide 0", compact.Peek(), wide.Peek())
	}
}

func TestSwitchAndCheckboxRows(t *testing.T) {
	sound, locked, wipe := ui.NewSignal(false), ui.NewSignal(true), ui.NewSignal(false)
	tt := newTester(500, 300, func(tk theme.Tokens) {
		kit.SwitchRow(tk, sound, "Sound", "Play a sound on reply.", nil)
		kit.SwitchRow(tk, locked, "Locked", "", kit.Flag(true))
		kit.CheckboxRow(tk, wipe, "Delete work directory", "Removes every file.")
	})
	if err := tt.Click("Sound"); err != nil {
		t.Fatal(err)
	}
	if !sound.Peek() {
		t.Error("switch row did not turn on")
	}
	if err := tt.Click("Locked"); err != nil {
		t.Fatal(err)
	}
	if !locked.Peek() {
		t.Error("disabled switch row changed")
	}
	if err := tt.Click("Delete work directory"); err != nil {
		t.Fatal(err)
	}
	if !wipe.Peek() {
		t.Error("checkbox row did not check")
	}
	if !tt.HasText("Removes every file.") {
		t.Error("checkbox description missing")
	}
}

func TestCopyButtonWritesClipboard(t *testing.T) {
	tt := newTester(400, 200, func(tk theme.Tokens) {
		kit.CopyButton(tk, "OPENBEE_TOKEN", "Copy key")
	})
	if err := tt.Click("Copy key"); err != nil {
		t.Fatal(err)
	}
	if got := tt.Clipboard(); got != "OPENBEE_TOKEN" {
		t.Errorf("clipboard = %q, want %q", got, "OPENBEE_TOKEN")
	}
	tt.Frame()
	if !tt.HasText(locales.ArcCopyButtonCopied()) {
		t.Fatal("copy button does not show the copied label")
	}
	tt.Advance(2 * time.Second)
	tt.Frame()
	if tt.HasText(locales.ArcCopyButtonCopied()) {
		t.Error("copied label stays after the feedback time")
	}
}

func TestSelectChooses(t *testing.T) {
	engine, size := ui.NewSignal("claude"), ui.NewSignal("")
	options := []kit.SelectOption{{Value: "claude", Text: "Claude Code"}, {Value: "codex", Text: "Codex"}, {Value: "pi", Text: "Pi"}}
	tt := newTester(500, 400, func(tk theme.Tokens) {
		kit.Select(tk, engine, "Engine", options, "")
		kit.Select(tk, size, "Size", options, "")
	})
	if !tt.HasText("Claude Code") {
		t.Fatal("select does not show the chosen option")
	}
	if !tt.HasText(locales.ArcSelectPlaceholder()) {
		t.Error("empty select does not show the placeholder")
	}
	if err := tt.Click("Engine"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("Codex") {
		t.Fatal("popup does not list the options")
	}
	if err := tt.Click("Codex"); err != nil {
		t.Fatal(err)
	}
	if engine.Peek() != "codex" {
		t.Errorf("engine = %q, want %q", engine.Peek(), "codex")
	}
	tt.Frame()
	if tt.HasText("Pi") {
		t.Error("popup stays open after choosing")
	}
}

func TestSelectDisabledOptionShowsButCannotBeChosen(t *testing.T) {
	engine := ui.NewSignal("gone")
	options := []kit.SelectOption{{Value: "claude", Text: "Claude Code"}, {Value: "pi", Text: "Pi"}, {Value: "gone", Text: "gone (not installed)", Disabled: true}}
	tt := newTester(500, 400, func(tk theme.Tokens) {
		kit.Select(tk, engine, "Engine", options, "")
	})
	if !tt.HasText("gone (not installed)") {
		t.Fatal("select does not show the disabled option it holds")
	}
	if err := tt.Click("Engine"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("Claude Code") || !tt.HasText("Pi") {
		t.Fatal("popup does not list the enabled options")
	}
	tt.Key(0, ui.KeyEnd)
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if engine.Peek() != "pi" {
		t.Errorf("engine = %q after End and Enter, want the last enabled option", engine.Peek())
	}
}

func TestSelectClickingADisabledOptionKeepsThePopupOpen(t *testing.T) {
	engine := ui.NewSignal("claude")
	options := []kit.SelectOption{{Value: "claude", Text: "Claude Code"}, {Value: "gone", Text: "Retired", Disabled: true}}
	tt := newTester(500, 400, func(tk theme.Tokens) {
		kit.Select(tk, engine, "Engine", options, "")
	})
	if err := tt.Click("Engine"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("Retired"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if engine.Peek() != "claude" {
		t.Errorf("engine = %q, want the disabled option ignored", engine.Peek())
	}
}

type toastQueue struct {
	rev   *ui.Signal[int]
	queue []kit.Toast
}

func newToastQueue(toasts ...kit.Toast) *toastQueue {
	return &toastQueue{rev: ui.NewSignal(0), queue: toasts}
}

func (q *toastQueue) push(t kit.Toast) {
	q.queue = append(q.queue, t)
	q.rev.Update(func(n int) int { return n + 1 })
}

func (q *toastQueue) track() { q.rev.Get() }

func TestShowToastsDrains(t *testing.T) {
	q := newToastQueue(kit.Toast{Tone: kit.ToneSuccess, Title: "Plugin installed", Description: "Telegram is ready."})
	tt := newTester(800, 600, func(tk theme.Tokens) {
		kit.ShowToasts(tk, q.track, &q.queue)
	})
	if len(q.queue) != 0 {
		t.Fatalf("queue holds %d toasts after a frame, want 0", len(q.queue))
	}
	tt.Frame()
	if !tt.HasText("Plugin installed") || !tt.HasText("Telegram is ready.") {
		t.Fatal("toast texts missing")
	}
	if err := tt.Click(locales.ArcToastDismiss()); err != nil {
		t.Fatal(err)
	}
	settle(tt)
	if tt.HasText("Plugin installed") {
		t.Error("dismissed toast still shows")
	}
	q.push(kit.Toast{Tone: kit.ToneDanger, Title: "Could not stop the task"})
	tt.Frame()
	if len(q.queue) != 0 || !tt.HasText("Could not stop the task") {
		t.Errorf("queue = %d, texts = %q after a later toast, want it shown", len(q.queue), tt.Texts())
	}
}

func TestToastsPauseOnlyOverTheCard(t *testing.T) {
	const w, h = 800, 600
	q := newToastQueue(kit.Toast{Tone: kit.ToneSuccess, Title: "Saved to Downloads", Description: "photo (1).png"})
	tt := newTester(w, h, func(tk theme.Tokens) {
		kit.ShowToasts(tk, q.track, &q.queue)
	})
	tt.Frame()
	card, ok := tt.Find("Saved to Downloads")
	if !ok {
		t.Fatalf("toast missing; texts %q", tt.Texts())
	}
	if card.X+card.W >= w || card.Y < theme.HeaderHeight || card.Y+card.H > h/2 {
		t.Fatalf("toast at %+v, want it in the top right corner below the header", card)
	}
	tt.MoveTo(ui.Point{X: card.X + card.W/2, Y: card.Y + card.H/2})
	tt.Advance(2 * kit.ToastTimeout)
	tt.Frame()
	if !tt.HasText("Saved to Downloads") {
		t.Fatal("the toast closed under the pointer")
	}
	tt.MoveTo(ui.Point{X: (card.X + card.W + w) / 2, Y: card.Y + card.H/2})
	tt.Advance(kit.ToastTimeout)
	settle(tt)
	if tt.HasText("Saved to Downloads") {
		t.Fatal("the toast stayed with the pointer beside it, want only the card to pause it")
	}
}

type overlayShot struct {
	name    string
	w, h    float32
	view    func()
	texts   []string
	prepare func(t *testing.T, tt *ui.Tester)
}

type widgetGallery struct {
	period, theme, tab     *ui.Signal[int]
	sound, multiline, lock *ui.Signal[bool]
	wipe, keep             *ui.Signal[bool]
	engine, size           *ui.Signal[string]
	toasts                 *toastQueue
}

var engineOptions = []kit.SelectOption{{Value: "claude", Text: "Claude Code"}, {Value: "codex", Text: "Codex"}, {Value: "pi", Text: "Pi"}}

func (g *widgetGallery) view() {
	theme.Install()
	tk := theme.Adaptive()
	ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(32), s.Gap(48), s.Align(s.Start)).Children(func() {
		ui.Column().Style(s.Width(560), s.Gap(24)).Children(func() {
			ui.Row().Style(s.Gap(20)).Children(func() {
				kit.WorkerAvatar(tk, avatar("w-1", "Ada Lovelace", "idle", nil), kit.AvatarSM, true)
				kit.WorkerAvatar(tk, avatar("w-2", "grace_hopper", "working", nil), kit.AvatarMD, true)
				kit.WorkerAvatar(tk, avatar("w-3", "Linus", "error", nil), kit.AvatarLG, true)
				kit.WorkerAvatar(tk, avatar("w-4", "张三", "paused", nil), kit.AvatarXL, true)
				kit.WorkerAvatar(tk, avatar("w-5", "Margaret Hamilton", "idle", nil), kit.AvatarXL, false)
			})
			ui.Row().Style(s.Gap(20)).Children(func() {
				for _, size := range []kit.AvatarSize{kit.AvatarSM, kit.AvatarMD, kit.AvatarLG, kit.AvatarXL} {
					kit.BeeAvatar(tk, size)
				}
				kit.UnknownAvatar(tk, kit.AvatarMD)
				kit.InitialsAvatar(tk, "Telegram Bot", kit.AvatarMD)
				kit.InitialsAvatar(tk, "discord", kit.AvatarLG)
				kit.PluginAvatar(tk, "Pi", squareLogo, kit.AvatarMD)
				kit.PluginAvatar(tk, "Pi", squareLogo, kit.AvatarLG)
			})
			kit.Segmented(tk, g.period, "Catalog", []kit.SegmentItem{{Text: "Market"}, {Text: "Installed"}, {Text: "Updates", Icon: "refresh-cw"}})
			kit.Segmented(tk, g.theme, "Theme", []kit.SegmentItem{{Icon: "sun", Tooltip: "Light"}, {Icon: "moon", Tooltip: "Dark"}, {Icon: "monitor", Tooltip: "System"}})
			kit.Tabs(tk, g.tab, "Worker", []string{"Profile", "Edit", "Env"})
			ui.Row().Style(s.Gap(12)).Children(func() {
				kit.CopyButton(tk, "OPENBEE_TOKEN", "")
				kit.CopyButton(tk, "OPENBEE_TOKEN", "Copy key")
			})
		})
		ui.Column().Style(s.Width(520), s.Gap(16)).Children(func() {
			kit.SwitchRow(tk, g.sound, "Read files", "Let the worker read files in its work directory.", nil)
			kit.SwitchRow(tk, g.lock, "Run commands", "Needs an administrator.", kit.Flag(true))
			kit.SwitchRow(tk, g.multiline, "Multi-line value", "", nil)
			kit.CheckboxRow(tk, g.wipe, "Delete work directory", "Removes every file the worker wrote.")
			kit.CheckboxRow(tk, g.keep, "Keep history", "")
			kit.Field(tk, "Engine", "", "", func() {
				kit.Select(tk, g.engine, "Engine", engineOptions, "")
			})
			kit.Field(tk, "Model", "Leave empty for the default.", "", func() {
				kit.Select(tk, g.size, "Model", engineOptions, "")
			})
		})
	})
	kit.ShowToasts(tk, g.toasts.track, &g.toasts.queue)
}

type overlayGallery struct {
	dialog, drawer, popover *ui.Signal[bool]
	engine, password, next  *ui.Signal[string]
	shown, nextShown        *ui.Signal[bool]
	tab                     *ui.Signal[int]
}

func newOverlayGallery() *overlayGallery {
	return &overlayGallery{
		dialog: ui.NewSignal(false), drawer: ui.NewSignal(false), popover: ui.NewSignal(false),
		engine: ui.NewSignal(""), password: ui.NewSignal(""), next: ui.NewSignal(""),
		shown: ui.NewSignal(false), nextShown: ui.NewSignal(false), tab: ui.NewSignal(0),
	}
}

func (g *overlayGallery) page(tk theme.Tokens) ui.Element {
	var anchor ui.Element
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(32), s.Gap(16), s.Align(s.Start)).Children(func() {
		ui.Text("Workers").Style(s.FontSize(22))
		ui.Text("Everything behind the overlay stays visible through the scrim.").Style(s.TextColor(tk.TextSecondary))
		ui.Row().Style(s.Gap(12)).Children(func() {
			anchor = kit.Button(tk, "Filters", kit.ButtonOpts{Variant: kit.Secondary, Icon: "sliders-horizontal"})
			kit.IconButton(tk, "settings", "Worker settings", kit.ButtonOpts{Variant: kit.Ghost})
			kit.Select(tk, g.engine, "Engine", engineOptions, "").Style(s.Width(240))
		})
		kit.Panel(tk, "Ada Lovelace", "Writes the release notes.", nil, func() {
			kit.Tabs(tk, g.tab, "Worker", []string{"Profile", "Edit", "Env"})
		}).Style(s.Width(560))
	})
	return anchor
}

func (g *overlayGallery) view() {
	theme.Install()
	tk := theme.Adaptive()
	anchor := g.page(tk)
	kit.Popover(tk, anchor, g.popover, 240, func() {
		for _, item := range []string{"Unread only", "Working now", "Has errors"} {
			ui.Row().Style(s.MinHeight(36), s.Padding(0, 11, 0, 11)).Children(func() { ui.Text(item) })
		}
	})
	kit.Dialog(tk, g.dialog, kit.DialogOpts{
		Title:       "Change password",
		Description: "Changing it signs you out of every session.",
		Footer: func() {
			kit.Button(tk, "Cancel", kit.ButtonOpts{Variant: kit.Secondary})
			kit.Button(tk, "Change password", kit.ButtonOpts{})
		},
	}, func() {
		ui.Column().Style(s.Gap(16)).Children(func() {
			kit.Field(tk, "Current password", "", "", func() {
				kit.PasswordInput(tk, g.password, g.shown, "Current password", "")
			})
			kit.Field(tk, "New password", "Use at least 6 characters.", "", func() {
				kit.PasswordInput(tk, g.next, g.nextShown, "New password", "")
			})
		})
	})
	kit.Drawer(tk, g.drawer, "Ada Lovelace", theme.DrawerMaxWidth, func() {
		ui.Column().Style(s.Gap(16), s.Align(s.Start)).Children(func() {
			kit.WorkerAvatar(tk, avatar("w-1", "Ada Lovelace", "working", nil), kit.AvatarXL, true)
			ui.Text("Writes the release notes and keeps the changelog short.").Style(s.TextColor(tk.TextSecondary))
			kit.Tabs(tk, g.tab, "Drawer tabs", []string{"Profile", "Edit", "Env"})
		})
	})
}

func overlayShots() []overlayShot {
	widgets := &widgetGallery{
		period: ui.NewSignal(0), theme: ui.NewSignal(2), tab: ui.NewSignal(0),
		sound: ui.NewSignal(true), multiline: ui.NewSignal(false), lock: ui.NewSignal(false),
		wipe: ui.NewSignal(true), keep: ui.NewSignal(false), engine: ui.NewSignal("codex"), size: ui.NewSignal(""),
		toasts: newToastQueue(
			kit.Toast{Tone: kit.ToneSuccess, Title: "Plugin installed", Description: "Telegram is ready to receive messages."},
			kit.Toast{Tone: kit.ToneDanger, Title: "Could not stop the task", Description: "connection refused"},
			kit.Toast{Tone: kit.ToneInfo, Title: "Notifications are on"},
		),
	}
	dialog := newOverlayGallery()
	dialog.dialog.Set(true)
	dialog.password.Set("hunter2")
	drawer := newOverlayGallery()
	drawer.drawer.Set(true)
	popover := newOverlayGallery()
	popover.popover.Set(true)
	selecting := newOverlayGallery()
	selecting.engine.Set("claude")
	return []overlayShot{
		{name: "kit-widgets", w: 1280, h: 860, view: widgets.view, texts: []string{"Market", "Profile", "Read files", "Codex", "Plugin installed"},
			prepare: func(t *testing.T, tt *ui.Tester) {
				if !tt.HasText(locales.ArcCopyButtonCopied()) {
					if err := tt.Click("Copy key"); err != nil {
						t.Fatal(err)
					}
				}
			}},
		{name: "kit-dialog", w: 1280, h: 800, view: dialog.view, texts: []string{"Change password", "Use at least 6 characters."}},
		{name: "kit-drawer", w: 1280, h: 800, view: drawer.view, texts: []string{"Ada Lovelace", "Drawer tabs"}},
		{name: "kit-popover", w: 1280, h: 800, view: popover.view, texts: []string{"Unread only"},
			prepare: func(t *testing.T, tt *ui.Tester) {
				tt.MoveTo(ui.Point{})
				tt.Advance(time.Second)
				r, ok := tt.Find("Worker settings")
				if !ok {
					t.Fatal("icon button not found")
				}
				tt.MoveTo(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
				tt.Advance(time.Second)
			}},
		{name: "kit-select", w: 1280, h: 800, view: selecting.view, texts: []string{"Claude Code"},
			prepare: func(t *testing.T, tt *ui.Tester) {
				if !tt.HasText("Pi") {
					if err := tt.Click("Engine"); err != nil {
						t.Fatal(err)
					}
				}
			}},
	}
}
