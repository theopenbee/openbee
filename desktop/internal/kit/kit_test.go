package kit_test

import (
	"fmt"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/theopenbee/openbee/desktop/internal/kit"
	"github.com/theopenbee/openbee/desktop/internal/theme"
	"github.com/theopenbee/openbee/desktop/locales"
)

func TestMain(m *testing.M) {
	if err := theme.RegisterFonts(); err != nil {
		fmt.Fprintln(os.Stderr, "register fonts:", err)
		os.Exit(1)
	}
	os.Exit(m.Run())
}

func newTester(w, h float32, build func(tk theme.Tokens)) *ui.Tester {
	return calmTester(func() {
		theme.Install()
		tk := theme.Adaptive()
		ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Padding(24), style.Gap(12), style.Align(style.Start)).Children(func() { build(tk) })
	}, w, h)
}

func calmTester(view func(), w, h float32) *ui.Tester {
	tt := ui.NewTester(view, w, h)
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	return tt
}

func settle(tt *ui.Tester) {
	tt.Advance(time.Second)
	tt.Frame()
}

func TestButtonClick(t *testing.T) {
	clicks := 0
	disabled, loading := ui.NewSignal(false), ui.NewSignal(false)
	tt := newTester(400, 200, func(tk theme.Tokens) {
		kit.Button(tk, "Save", kit.ButtonOpts{Disabled: disabled.Get, Loading: loading.Get}).OnClick(func() { clicks++ })
	})
	if err := tt.Click("Save"); err != nil {
		t.Fatal(err)
	}
	if clicks != 1 {
		t.Fatalf("clicks after one click = %d, want 1", clicks)
	}
	tt.Key(0, ui.KeyEnter)
	if clicks != 2 {
		t.Fatalf("clicks after Enter on the focused button = %d, want 2", clicks)
	}
	settle(tt)
	if tt.FrameRequested() {
		t.Error("an idle button keeps asking for frames")
	}

	disabled.Set(true)
	tt.Frame()
	if err := tt.Click("Save"); err != nil {
		t.Fatal(err)
	}
	if clicks != 2 {
		t.Errorf("disabled button fired: clicks = %d, want 2", clicks)
	}

	disabled.Set(false)
	loading.Set(true)
	tt.Frame()
	r, ok := tt.Find("Save")
	if !ok {
		t.Fatal("loading button is gone")
	}
	tt.ClickAt(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
	if !tt.Focused("Save") {
		t.Fatal("loading button does not keep the keyboard focus")
	}
	tt.Key(0, ui.KeyEnter)
	tt.Key(0, ui.KeySpace)
	if clicks != 2 {
		t.Errorf("loading button fired: clicks = %d, want 2", clicks)
	}
	settle(tt)
	tt.Advance(100 * time.Millisecond)
	if !tt.FrameRequested() {
		t.Error("loading button shows no turning spinner")
	}
}

func TestInertButtonSwallowsClicks(t *testing.T) {
	clicks := 0
	tt := newTester(400, 200, func(tk theme.Tokens) {
		kit.Button(tk, "Save", kit.ButtonOpts{Inert: true}).OnClick(func() { clicks++ })
	})
	r, ok := tt.Find("Save")
	if !ok {
		t.Fatal("inert button is gone")
	}
	tt.ClickAt(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
	tt.Key(0, ui.KeyEnter)
	tt.Key(0, ui.KeySpace)
	if clicks != 0 {
		t.Errorf("inert button fired: clicks = %d, want 0", clicks)
	}
	if !tt.HasText("Save") {
		t.Error("inert button hides its label")
	}
}

func TestButtonWrapKeepsToItsColumn(t *testing.T) {
	long := strings.Repeat("Roll the release back ", 6)
	tt := newTester(400, 300, func(tk theme.Tokens) {
		ui.Column().Style(style.Width(240), style.Align(style.Start)).Children(func() {
			kit.Button(tk, long, kit.ButtonOpts{Variant: kit.Secondary, Size: kit.SizeSM, Wrap: true}).Style(style.MaxWidth(style.Percent(100)))
			kit.Button(tk, "Keep", kit.ButtonOpts{Variant: kit.Secondary, Size: kit.SizeSM, Wrap: true})
		})
	})
	settle(tt)
	wrapped, _ := tt.Find(long)
	short, _ := tt.Find("Keep")
	if wrapped.W > 240 || wrapped.H <= theme.ControlSM {
		t.Fatalf("wrapped button = %+v, want at most 240 wide and taller than one line", wrapped)
	}
	if short.H != theme.ControlSM {
		t.Fatalf("short wrapping button height = %v, want %v", short.H, theme.ControlSM)
	}
}

func TestIconButtonHasLabel(t *testing.T) {
	clicks := 0
	tt := newTester(300, 160, func(tk theme.Tokens) {
		kit.IconButton(tk, "plus", "New worker", kit.ButtonOpts{Variant: kit.Ghost, Size: kit.SizeSM}).OnClick(func() { clicks++ })
	})
	r, ok := tt.Find("New worker")
	if !ok {
		t.Fatal("icon button not found by its label")
	}
	if r.W != theme.ControlSM || r.H != theme.ControlSM {
		t.Errorf("small icon button is %vx%v, want %vx%v", r.W, r.H, theme.ControlSM, theme.ControlSM)
	}
	if err := tt.Click("New worker"); err != nil {
		t.Fatal(err)
	}
	if clicks != 1 {
		t.Errorf("clicks = %d, want 1", clicks)
	}
}

func TestCopyIconButtonCopies(t *testing.T) {
	tt := newTester(300, 160, func(tk theme.Tokens) {
		kit.CopyIconButton(tk, "hello there", "Copy message")
	})
	r, ok := tt.Find("Copy message")
	if !ok {
		t.Fatal("copy button not found by its label")
	}
	if r.W != theme.ControlSM || r.H != theme.ControlSM {
		t.Errorf("copy button is %vx%v, want %vx%v", r.W, r.H, theme.ControlSM, theme.ControlSM)
	}
	if err := tt.Click("Copy message"); err != nil {
		t.Fatal(err)
	}
	if got := tt.Clipboard(); got != "hello there" {
		t.Errorf("clipboard = %q", got)
	}
	if got := tt.Announcements(); len(got) != 1 || got[0] != locales.ArcCopyButtonCopiedAnnouncement("Copy message") {
		t.Errorf("announcements = %q", got)
	}
}

func TestPasswordToggle(t *testing.T) {
	value, shown := ui.NewSignal("hunter2"), ui.NewSignal(false)
	tt := newTester(400, 200, func(tk theme.Tokens) {
		kit.PasswordInput(tk, value, shown, "Password", "Enter password")
	})
	if _, ok := tt.Find("Password"); !ok {
		t.Fatal("password input not found by its label")
	}
	if err := tt.Click(locales.ArcPasswordFieldShow()); err != nil {
		t.Fatal(err)
	}
	if !shown.Peek() {
		t.Fatal("show button did not reveal the password")
	}
	if err := tt.Click(locales.ArcPasswordFieldHide()); err != nil {
		t.Fatal(err)
	}
	if shown.Peek() {
		t.Error("hide button did not hide the password")
	}
}

func TestPasswordInputNamedToggle(t *testing.T) {
	value, shown := ui.NewSignal("hunter2"), ui.NewSignal(false)
	tt := newTester(400, 200, func(tk theme.Tokens) {
		kit.PasswordInputNamed(tk, value, shown, "Value", "", "Show value", "Hide value")
	})
	if err := tt.Click("Show value"); err != nil {
		t.Fatal(err)
	}
	if !shown.Peek() {
		t.Fatal("the custom show button did not reveal the value")
	}
	if _, ok := tt.Find(locales.ArcPasswordFieldHide()); ok {
		t.Error("the default hide name is still shown")
	}
	if err := tt.Click("Hide value"); err != nil {
		t.Fatal(err)
	}
	if shown.Peek() {
		t.Error("the custom hide button did not hide the value")
	}
}

func TestFieldShowsError(t *testing.T) {
	value, errText := ui.NewSignal(""), ui.NewSignal("")
	tt := newTester(400, 240, func(tk theme.Tokens) {
		kit.Field(tk, "Username", "Letters and digits only", errText, func() {
			kit.TextInput(tk, value, "Username", "admin")
		})
	})
	if !tt.HasText("Letters and digits only") {
		t.Error("help text missing")
	}
	if tt.HasText("Username is required") {
		t.Error("error shown while valid")
	}
	errText.Set("Username is required")
	tt.Frame()
	if !tt.HasText("Username is required") {
		t.Error("error text missing")
	}
	if err := tt.Click("Username"); err != nil {
		t.Fatal(err)
	}
	tt.Type("ada")
	if value.Peek() != "ada" {
		t.Errorf("typed into the field's input: value = %q, want %q", value.Peek(), "ada")
	}
}

func TestAlertDismiss(t *testing.T) {
	dismissed := 0
	tt := newTester(500, 200, func(tk theme.Tokens) {
		kit.Alert(tk, kit.AlertOpts{Tone: kit.ToneInfo, Title: "Turn on notifications", Body: "Get a ping on replies.", OnDismiss: func() { dismissed++ }})
	})
	if !tt.HasText("Turn on notifications") || !tt.HasText("Get a ping on replies.") {
		t.Fatal("alert texts missing")
	}
	if err := tt.Click(locales.ArcAlertDismiss("Turn on notifications")); err != nil {
		t.Fatal(err)
	}
	if dismissed != 1 {
		t.Errorf("OnDismiss calls = %d, want 1", dismissed)
	}
}

func TestAlertAction(t *testing.T) {
	retried := 0
	tt := newTester(500, 220, func(tk theme.Tokens) {
		kit.Alert(tk, kit.AlertOpts{Tone: kit.ToneDanger, Title: "Could not load variables", Body: "connection refused", ActionLabel: "Retry", OnAction: func() { retried++ }})
	})
	if _, ok := tt.Find(locales.ArcAlertDismiss("Could not load variables")); ok {
		t.Error("alert without OnDismiss shows a dismiss button")
	}
	if err := tt.Click("Retry"); err != nil {
		t.Fatal(err)
	}
	if retried != 1 {
		t.Errorf("OnAction calls = %d, want 1", retried)
	}
}

func TestAlertActionLoadingSwallowsClicks(t *testing.T) {
	retried := 0
	loading := ui.NewSignal(true)
	tt := newTester(500, 220, func(tk theme.Tokens) {
		kit.Alert(tk, kit.AlertOpts{Tone: kit.ToneDanger, Title: "Could not load variables", ActionLabel: "Retry",
			ActionLoading: loading.Get, OnAction: func() { retried++ }})
	})
	_ = tt.Click("Retry")
	if retried != 0 {
		t.Fatalf("OnAction calls = %d while the action loads, want none", retried)
	}
	loading.Set(false)
	tt.Frame()
	if err := tt.Click("Retry"); err != nil {
		t.Fatal(err)
	}
	if retried != 1 {
		t.Errorf("OnAction calls = %d after loading, want 1", retried)
	}
}

func TestEmptyStateAction(t *testing.T) {
	created := 0
	tt := newTester(500, 360, func(tk theme.Tokens) {
		kit.EmptyState(tk, "bot", "No workers yet", "Create a worker to start chatting.", func() {
			kit.Button(tk, "New worker", kit.ButtonOpts{Icon: "plus"}).OnClick(func() { created++ })
		})
	})
	if !tt.HasText("No workers yet") || !tt.HasText("Create a worker to start chatting.") {
		t.Fatal("empty state texts missing")
	}
	if err := tt.Click("New worker"); err != nil {
		t.Fatal(err)
	}
	if created != 1 {
		t.Errorf("action clicks = %d, want 1", created)
	}
}

type gallery struct {
	name, password, notes, invalid *ui.Signal[string]
	shown                          *ui.Signal[bool]
}

func newGallery() *gallery {
	return &gallery{name: ui.NewSignal("Ada Lovelace"), password: ui.NewSignal("hunter2"), notes: ui.NewSignal(""), invalid: ui.NewSignal("openbee"), shown: ui.NewSignal(false)}
}

func (g *gallery) view() {
	theme.Install()
	tk := theme.Adaptive()
	ui.Row().Style(style.Width(style.Fill), style.Height(style.Fill), style.Padding(32), style.Gap(40), style.Align(style.Start)).Children(func() {
		ui.Column().Style(style.Width(640), style.Gap(20)).Children(func() { g.controls(tk) })
		ui.Column().Style(style.Grow(1), style.MinWidth(0), style.Gap(20)).Children(func() { g.feedback(tk) })
	})
}

func (g *gallery) controls(tk theme.Tokens) {
	variants := []struct {
		name string
		v    kit.Variant
	}{{"Primary", kit.Primary}, {"Secondary", kit.Secondary}, {"Ghost", kit.Ghost}, {"Danger", kit.Danger}}
	for _, v := range variants {
		ui.Row().Style(style.Gap(12), style.Wrap(true)).Children(func() {
			kit.Button(tk, v.name, kit.ButtonOpts{Variant: v.v, Size: kit.SizeSM})
			kit.Button(tk, v.name, kit.ButtonOpts{Variant: v.v, Icon: "plus"})
			kit.Button(tk, v.name, kit.ButtonOpts{Variant: v.v, Size: kit.SizeLG})
			kit.Button(tk, v.name, kit.ButtonOpts{Variant: v.v, Loading: kit.Flag(true)})
			kit.Button(tk, v.name, kit.ButtonOpts{Variant: v.v, Disabled: kit.Flag(true)})
			kit.IconButton(tk, "settings", v.name+" settings", kit.ButtonOpts{Variant: v.v, Size: kit.SizeSM})
		})
	}
	kit.Field(tk, "Display name", "Shown in chats.", "", func() {
		kit.TextInput(tk, g.name, "Display name", "Ada Lovelace")
	})
	kit.Field(tk, "Password", "", "", func() {
		kit.PasswordInput(tk, g.password, g.shown, "Password", "Enter password")
	})
	kit.Field(tk, "Server", "", "Enter a valid URL.", func() {
		kit.TextInput(tk, g.invalid, "Server", "https://openbee.example.com")
	})
	kit.Field(tk, "Notes", "", "", func() {
		kit.TextArea(tk, g.notes, "Notes", "Anything the worker should know", 3, 6)
	})
}

func (g *gallery) feedback(tk theme.Tokens) {
	kit.Alert(tk, kit.AlertOpts{Tone: kit.ToneInfo, Title: "Turn on notifications", Body: "Get a desktop notification when a worker replies.", OnDismiss: func() {}})
	kit.Alert(tk, kit.AlertOpts{Tone: kit.ToneSuccess, Title: "Password changed"})
	kit.Alert(tk, kit.AlertOpts{Tone: kit.ToneWarning, Title: "Connection lost", Body: "Reconnecting to the server."})
	kit.Alert(tk, kit.AlertOpts{Tone: kit.ToneDanger, Title: "Could not load variables", Body: "dial tcp 127.0.0.1:8080: connection refused", ActionLabel: "Retry", OnAction: func() {}})
	ui.Row().Style(style.Gap(8)).Children(func() {
		kit.Badge(tk, "Idle", kit.ToneNeutral)
		kit.Badge(tk, "3 set", kit.ToneInfo)
		kit.Badge(tk, "Running", kit.ToneSuccess)
		kit.Badge(tk, "Retrying", kit.ToneWarning)
		kit.Badge(tk, "Failed", kit.ToneDanger)
	})
	ui.Row().Style(style.Gap(12)).Children(func() {
		kit.Spinner(tk, 16)
		kit.Shimmer("Thinking about your request")
	})
	ui.Row().Style(style.Gap(16)).Children(func() {
		kit.SkeletonCircle(tk, theme.ControlMD)
		ui.Column().Style(style.Grow(1), style.Gap(12)).Children(func() {
			kit.SkeletonBar(tk, 160, 16)
			kit.SkeletonBar(tk, 0, 12)
			kit.SkeletonBar(tk, 240, 12)
		})
	})
	kit.Panel(tk, "Installed plugins", "Channels and tools running on this server.", func() {
		kit.Button(tk, "Install", kit.ButtonOpts{Variant: kit.Secondary, Size: kit.SizeSM, Icon: "plus"})
	}, func() {
		kit.EmptyState(tk, "puzzle", "No plugins yet", "Install a plugin to connect a channel.", func() {
			kit.Button(tk, "Browse plugins", kit.ButtonOpts{Variant: kit.Secondary})
		})
	})
}

func TestKitGallery(t *testing.T) {
	g := newGallery()
	tt := calmTester(g.view, 1280, 1040)
	tt.SetScale(2)
	for _, text := range []string{"Primary", "Display name", "Turn on notifications", "Running", "Installed plugins", "No plugins yet", "Thinking about your request"} {
		if !tt.HasText(text) {
			t.Errorf("gallery is missing %q", text)
		}
	}
	shoot(t, tt, "kit-gallery", nil)
	for _, s := range append(overlayShots(), comboShots()...) {
		tt := calmTester(s.view, s.w, s.h)
		tt.SetScale(2)
		for _, text := range s.texts {
			if !tt.HasText(text) {
				t.Errorf("%s is missing %q", s.name, text)
			}
		}
		shoot(t, tt, s.name, s.prepare)
	}
}

func shoot(t *testing.T, tt *ui.Tester, name string, prepare func(t *testing.T, tt *ui.Tester)) {
	t.Helper()
	dir := os.Getenv("OPENBEE_SCREENS_DIR")
	if dir == "" {
		return
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, mode := range []string{"light", "dark"} {
		tt.SetDark(mode == "dark")
		tt.Frame()
		if prepare != nil {
			prepare(t, tt)
		}
		tt.Advance(400 * time.Millisecond)
		tt.Frame()
		writePNG(t, tt, filepath.Join(dir, name+"-"+mode+".png"))
	}
}

func writePNG(t *testing.T, tt *ui.Tester, path string) {
	t.Helper()
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, tt.Image()); err != nil {
		t.Fatal(err)
	}
}
