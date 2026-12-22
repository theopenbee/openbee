package account_test

import (
	"image"
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/theopenbee/openbee/desktop/internal/fakeapi"
	"github.com/theopenbee/openbee/desktop/internal/store"
	"github.com/theopenbee/openbee/desktop/internal/theme"
	"github.com/theopenbee/openbee/desktop/internal/views/route"
	"github.com/theopenbee/openbee/desktop/internal/views/settings"
	"github.com/theopenbee/openbee/desktop/internal/views/testkit"
	"github.com/theopenbee/openbee/desktop/locales"
)

const (
	wideW, wideH = 1440, 900
	username     = "admin"
	password     = "secret"
	fresh        = "secret2"
)

type fixture struct {
	*testkit.Harness
	t *testing.T
}

func signedIn(t *testing.T) *fixture {
	t.Helper()
	return &fixture{Harness: testkit.SignedIn(t, wideW, wideH, nil), t: t}
}

func (f *fixture) click(name string) {
	f.t.Helper()
	if err := f.T.Click(name); err != nil {
		f.t.Fatalf("click %q: %v (texts %q)", name, err, f.T.Texts())
	}
	f.Settle()
}

func (f *fixture) untracked() {
	f.t.Helper()
	if u := f.T.Untracked(); len(u) > 0 {
		f.t.Fatalf("untracked: %v", u)
	}
}

func (f *fixture) openMenu() {
	f.t.Helper()
	f.click(locales.ArcUserMenuTrigger(username))
	if !f.T.HasText(locales.AccountChangePassword()) {
		f.t.Fatalf("menu did not open; texts %q", f.T.Texts())
	}
}

func (f *fixture) openPasswordDialog() {
	f.t.Helper()
	f.openMenu()
	f.click(locales.AccountChangePassword())
	if !f.T.HasText(locales.AccountChangePasswordDescription()) {
		f.t.Fatalf("password dialog did not open; texts %q", f.T.Texts())
	}
}

func (f *fixture) fill(label, text string) {
	f.t.Helper()
	f.click(label)
	f.T.Command("selectAll")
	f.T.Type(text)
	f.Settle()
}

func (f *fixture) submit() {
	f.t.Helper()
	f.T.Key(0, ui.KeyEnter)
	f.Settle()
}

func (f *fixture) shows(text string) bool {
	return slices.Contains(f.T.Texts(), text)
}

func (f *fixture) wantShown(texts ...string) {
	f.t.Helper()
	for _, text := range texts {
		if !f.shows(text) {
			f.t.Fatalf("screen does not show %q; texts %q", text, f.T.Texts())
		}
	}
}

func (f *fixture) wantHidden(texts ...string) {
	f.t.Helper()
	for _, text := range texts {
		if f.shows(text) {
			f.t.Fatalf("screen still shows %q; texts %q", text, f.T.Texts())
		}
	}
}

func (f *fixture) wantErrorBelow(errText, field, next string) {
	f.t.Helper()
	got, ok := f.T.Find(errText)
	above, okAbove := f.T.Find(field)
	below, okBelow := f.T.Find(next)
	if !ok || !okAbove || !okBelow {
		f.t.Fatalf("missing %q, %q or %q; texts %q", errText, field, next, f.T.Texts())
	}
	if got.Y <= above.Y || got.Y >= below.Y {
		f.t.Fatalf("%q at y=%v is not between %q (y=%v) and %q (y=%v)", errText, got.Y, field, above.Y, next, below.Y)
	}
}

func count(texts []string, want string) int {
	n := 0
	for _, text := range texts {
		if text == want {
			n++
		}
	}
	return n
}

func TestTriggerShowsOnlyTheUsername(t *testing.T) {
	f := signedIn(t)
	label := locales.ArcUserMenuTrigger(username)
	trigger, ok0 := f.T.Find(label)
	name, ok1 := f.T.Find(username)
	if !ok0 || !ok1 {
		t.Fatalf("trigger or username missing; texts %q", f.T.Texts())
	}
	for _, text := range f.T.Texts() {
		r, _ := f.T.Find(text)
		if text != label && r.X >= name.X+name.W && r.X+r.W <= trigger.X+trigger.W && r.Y >= trigger.Y && r.Y+r.H <= trigger.Y+trigger.H {
			t.Fatalf("trigger shows %q after the username; texts %q", text, f.T.Texts())
		}
	}
	f.openMenu()
	if got := count(f.T.Texts(), username); got != 1 {
		t.Fatalf("%q shown %d times with the menu open, want only the trigger; texts %q", username, got, f.T.Texts())
	}
	f.wantShown(locales.AccountChangePassword(), locales.AboutCheckUpdates(), locales.ArcUserMenuTheme(),
		locales.ArcUserMenuLanguage(), locales.ArcUserMenuNotifications(), locales.ArcUserMenuSignOut())
	f.untracked()
}

func TestLongUsernameKeepsFooterInSidebar(t *testing.T) {
	long := "maximilian.alexander.longname"
	f := &fixture{Harness: testkit.SignedIn(t, wideW, wideH, func(st *fakeapi.State) { st.Username = long }), t: t}
	trigger, ok0 := f.T.Find(locales.ArcUserMenuTrigger(long))
	name, ok1 := f.T.Find(long)
	gear, ok2 := f.T.Find(locales.NavSettings())
	if !ok0 || !ok1 || !ok2 {
		t.Fatalf("footer missing; texts %q", f.T.Texts())
	}
	if name.X+name.W > trigger.X+trigger.W || trigger.X+trigger.W > gear.X {
		t.Fatalf("trigger %+v, name %+v and settings %+v overlap", trigger, name, gear)
	}
	if gear.X+gear.W > theme.SidebarWidth {
		t.Fatalf("settings ends at %v, past the sidebar width %v", gear.X+gear.W, theme.SidebarWidth)
	}
}

func TestMenuChecksForUpdates(t *testing.T) {
	u := &testkit.Updater{}
	f := &fixture{Harness: testkit.SignedInWith(t, wideW, wideH, nil, testkit.WithUpdater(u, "1.0.6")), t: t}
	f.openMenu()
	f.click(locales.AboutCheckUpdates())
	if got, want := f.Root.Nav().Path(), route.Settings(settings.SectionAbout, ""); got != want {
		t.Fatalf("path = %q, want %q", got, want)
	}
	if u.Checks != 1 {
		t.Fatalf("checks = %d, want 1", u.Checks)
	}
	f.wantHidden(locales.AccountChangePassword())
	f.wantShown(locales.AboutCheckUpdates(), locales.AboutAutoCheck())
}

func TestMenuOpensAboutWithoutSelfUpdate(t *testing.T) {
	f := signedIn(t)
	f.openMenu()
	f.click(locales.AboutCheckUpdates())
	if got, want := f.Root.Nav().Path(), route.Settings(settings.SectionAbout, ""); got != want {
		t.Fatalf("path = %q, want %q", got, want)
	}
	f.wantShown(locales.AboutDownloadLatest())
}

func TestThemeSwitch(t *testing.T) {
	f := signedIn(t)
	f.openMenu()
	f.click(locales.ArcUserMenuThemesLight())
	if got := f.Fix.Themes[len(f.Fix.Themes)-1]; got != "light" {
		t.Fatalf("last theme source = %q, want light", got)
	}
	if got := f.Fix.Prefs.Load().Theme; got != "light" {
		t.Fatalf("saved theme = %q, want light", got)
	}
	f.click(locales.ArcUserMenuThemesSystem())
	if got := f.Fix.Themes[len(f.Fix.Themes)-1]; got != "system" {
		t.Fatalf("last theme source = %q, want system", got)
	}
}

func TestLanguageSwitch(t *testing.T) {
	f := signedIn(t)
	f.openMenu()
	f.click("中文")
	if got := f.Fix.Prefs.Load().Language; got != "zh" {
		t.Fatalf("saved language = %q, want zh", got)
	}
	f.wantShown(locales.In("zh").ArcUserMenuSignOut(), locales.In("zh").AccountChangePassword())
	f.wantHidden(locales.In("en").ArcUserMenuSignOut())
	f.click("EN")
	f.wantShown(locales.In("en").ArcUserMenuSignOut())
}

func TestNotificationsDisabledWhenUnsupported(t *testing.T) {
	f := signedIn(t)
	f.Fix.Notifier.Unsupported = true
	f.Settle()
	f.openMenu()
	f.wantShown(locales.NotificationsUnavailableDesktop())
	_ = f.T.Click(locales.ArcUserMenuTogglesOn())
	f.Settle()
	if got := f.Fix.Prefs.Load().Notifications; got != "" {
		t.Fatalf("saved notifications = %q, want unset", got)
	}
}

func TestNotificationsDisabledWhenDenied(t *testing.T) {
	f := signedIn(t)
	f.Store.Prefs.NotificationsDenied = true
	f.Settle()
	f.openMenu()
	f.wantShown(locales.NotificationsUnavailableDeniedDesktop())
	f.wantHidden(locales.NotificationsUnavailableDenied(), locales.NotificationsUnavailableDesktop())
	_ = f.T.Click(locales.ArcUserMenuTogglesOn())
	f.Settle()
	if got := f.Fix.Prefs.Load().Notifications; got != "" {
		t.Fatalf("saved notifications = %q, want unset", got)
	}
}

func TestNotificationsToggle(t *testing.T) {
	f := signedIn(t)
	f.openMenu()
	f.wantHidden(locales.NotificationsUnavailableDesktop(), locales.NotificationsUnavailableDeniedDesktop(), locales.NotificationsUnavailableDenied())
	f.click(locales.ArcUserMenuTogglesOn())
	if got := f.Fix.Prefs.Load().Notifications; got != "on" {
		t.Fatalf("saved notifications = %q, want on", got)
	}
	if len(f.Fix.Notifier.Shown) != 1 {
		t.Fatalf("notifications shown = %d, want the confirmation", len(f.Fix.Notifier.Shown))
	}
	f.click(locales.ArcUserMenuTogglesOff())
	if got := f.Fix.Prefs.Load().Notifications; got != "off" {
		t.Fatalf("saved notifications = %q, want off", got)
	}
}

func TestSignOut(t *testing.T) {
	f := signedIn(t)
	f.openMenu()
	f.click(locales.ArcUserMenuSignOut())
	if f.Store.Phase != store.PhaseLogin {
		t.Fatalf("Phase = %v, want PhaseLogin", f.Store.Phase)
	}
	f.wantShown(locales.LoginTitle())
}

func TestKeyboardOpensMenuAndTabCloses(t *testing.T) {
	f := signedIn(t)
	f.openMenu()
	f.T.Key(0, ui.KeyEscape)
	f.Settle()
	f.wantHidden(locales.AccountChangePassword())
	if !f.T.Focused(locales.ArcUserMenuTrigger(username)) {
		t.Fatalf("trigger lost the focus when Escape closed the menu; texts %q", f.T.Texts())
	}
	f.T.Key(0, ui.KeyDown)
	f.Settle()
	f.wantShown(locales.AccountChangePassword())
	if !f.T.Focused(locales.AccountChangePassword()) {
		t.Fatalf("ArrowDown did not focus the first item; texts %q", f.T.Texts())
	}
	f.T.Key(0, ui.KeyTab)
	f.Settle()
	f.wantHidden(locales.AccountChangePassword())
	if !f.T.Focused(locales.ArcUserMenuTrigger(username)) {
		t.Fatalf("trigger lost the focus when Tab closed the menu; texts %q", f.T.Texts())
	}
	f.T.Key(0, ui.KeyUp)
	f.Settle()
	if !f.T.Focused(locales.ArcUserMenuSignOut()) {
		t.Fatalf("ArrowUp did not focus the last item; texts %q", f.T.Texts())
	}
}

func TestTabClosesMenuOpenedByClick(t *testing.T) {
	f := signedIn(t)
	f.openMenu()
	f.T.Key(0, ui.KeyTab)
	f.Settle()
	f.wantHidden(locales.AccountChangePassword())
	if !f.T.Focused(locales.ArcUserMenuTrigger(username)) {
		t.Fatalf("trigger lost the focus when Tab closed the menu; texts %q", f.T.Texts())
	}
}

func TestTabClosesMenuOpenedByEnter(t *testing.T) {
	f := signedIn(t)
	f.openMenu()
	f.T.Key(0, ui.KeyEscape)
	f.Settle()
	f.wantHidden(locales.AccountChangePassword())
	f.T.Key(0, ui.KeyEnter)
	f.Settle()
	f.wantShown(locales.AccountChangePassword())
	f.T.Key(0, ui.KeyTab)
	f.Settle()
	f.wantHidden(locales.AccountChangePassword())
	if !f.T.Focused(locales.ArcUserMenuTrigger(username)) {
		t.Fatalf("trigger lost the focus when Tab closed the menu; texts %q", f.T.Texts())
	}
}

func menuTop(t *testing.T, f *fixture) float32 {
	t.Helper()
	r, ok := f.T.Find(locales.AccountChangePassword())
	if !ok {
		t.Fatalf("first item not found; texts %q", f.T.Texts())
	}
	return r.Y
}

func TestMenuRowsAreEvenlySpaced(t *testing.T) {
	f := signedIn(t)
	f.openMenu()
	item, ok0 := f.T.Find(locales.AccountChangePassword())
	updates, ok1 := f.T.Find(locales.AboutCheckUpdates())
	keys, ok2 := f.T.Find(locales.ShortcutsTitle())
	themeRow, ok3 := f.T.Find(locales.ArcUserMenuTheme())
	language, ok4 := f.T.Find(locales.ArcUserMenuLanguage())
	notifications, ok5 := f.T.Find(locales.ArcUserMenuNotifications())
	signOut, ok6 := f.T.Find(locales.ArcUserMenuSignOut())
	if !ok0 || !ok1 || !ok2 || !ok3 || !ok4 || !ok5 || !ok6 {
		t.Fatalf("menu rows missing; texts %q", f.T.Texts())
	}
	row := item.H
	for name, got := range map[string]float32{
		"check for updates":  updates.Y - item.Y,
		"keyboard shortcuts": keys.Y - updates.Y,
		"language":           language.Y - themeRow.Y,
		"notifications":      notifications.Y - language.Y,
		"sign out":           (signOut.Y - item.Y) / 6,
	} {
		if got < row-0.1 || got > row+0.1 {
			t.Fatalf("%s row is %v below the previous one, want %v", name, got, row)
		}
	}
}

func TestNotificationNoteKeepsMenuHeight(t *testing.T) {
	plain := signedIn(t)
	plain.openMenu()
	noted := signedIn(t)
	noted.Fix.Notifier.Unsupported = true
	noted.Settle()
	noted.openMenu()
	noted.wantShown(locales.NotificationsUnavailableDesktop())
	if got, want := menuTop(t, noted), menuTop(t, plain); got != want {
		t.Fatalf("menu top with the note = %v, want %v without it", got, want)
	}
}

func TestPasswordValidation(t *testing.T) {
	f := signedIn(t)
	f.openPasswordDialog()
	if !f.T.Focused(locales.AccountCurrentPassword()) {
		t.Fatalf("current password is not focused on open; texts %q", f.T.Texts())
	}
	f.submit()
	f.wantShown(locales.AccountCurrentRequired(), locales.AccountErrorTooShort())
	f.wantHidden(locales.AccountErrorMismatch(), locales.AccountNewPasswordHint())
	f.wantErrorBelow(locales.AccountCurrentRequired(), locales.AccountCurrentPassword(), locales.AccountNewPassword())
	f.wantErrorBelow(locales.AccountErrorTooShort(), locales.AccountNewPassword(), locales.AccountConfirmPassword())
	if !f.T.Focused(locales.AccountCurrentPassword()) {
		t.Fatalf("first invalid field is not focused; texts %q", f.T.Texts())
	}

	f.fill(locales.AccountCurrentPassword(), password)
	f.wantHidden(locales.AccountCurrentRequired())
	f.fill(locales.AccountNewPassword(), "12345")
	f.wantHidden(locales.AccountErrorTooShort())
	f.wantShown(locales.AccountNewPasswordHint())
	f.submit()
	f.wantShown(locales.AccountErrorTooShort())
	f.wantHidden(locales.AccountCurrentRequired(), locales.AccountErrorSameAsOld(), locales.AccountErrorMismatch())
	if !f.T.Focused(locales.AccountNewPassword()) {
		t.Fatalf("new password is not focused after its error; texts %q", f.T.Texts())
	}

	f.fill(locales.AccountNewPassword(), password)
	f.submit()
	f.wantShown(locales.AccountErrorSameAsOld())
	f.wantHidden(locales.AccountErrorTooShort(), locales.AccountErrorMismatch())

	f.fill(locales.AccountNewPassword(), fresh)
	f.fill(locales.AccountConfirmPassword(), "secret3")
	f.submit()
	f.wantShown(locales.AccountErrorMismatch())
	f.wantHidden(locales.AccountErrorSameAsOld(), locales.AccountErrorTooShort())
	f.wantErrorBelow(locales.AccountErrorMismatch(), locales.AccountConfirmPassword(), locales.CommonCancel())
	if calls := f.Fake.Calls("POST", "/api/me/password"); len(calls) != 0 {
		t.Fatalf("validation sent %d requests, want none", len(calls))
	}
	f.untracked()
}

func TestPasswordWrongCurrent(t *testing.T) {
	f := signedIn(t)
	f.openPasswordDialog()
	f.fill(locales.AccountCurrentPassword(), "wrong")
	f.fill(locales.AccountNewPassword(), fresh)
	f.fill(locales.AccountConfirmPassword(), fresh)
	f.submit()
	want := locales.ErrorsOldPasswordIncorrect()
	f.wantShown(want)
	f.wantHidden(locales.AccountErrorTitle(), locales.AccountPasswordChanged())
	f.wantErrorBelow(want, locales.AccountCurrentPassword(), locales.AccountNewPassword())
	if !f.T.Focused(locales.AccountCurrentPassword()) {
		t.Fatalf("current password is not focused after the server error; texts %q", f.T.Texts())
	}
	if f.Store.Phase != store.PhaseReady {
		t.Fatalf("Phase = %v, want PhaseReady", f.Store.Phase)
	}
}

func fillValid(f *fixture) {
	f.fill(locales.AccountCurrentPassword(), password)
	f.fill(locales.AccountNewPassword(), fresh)
	f.fill(locales.AccountConfirmPassword(), fresh)
	f.submit()
}

func TestPasswordSuccessThenCloseSignsOut(t *testing.T) {
	f := signedIn(t)
	f.openPasswordDialog()
	fillValid(f)
	f.wantShown(locales.AccountPasswordChanged(), locales.AccountPasswordChangedRelogin())
	f.wantHidden(locales.AccountCurrentPassword())
	if f.Store.Phase != store.PhaseReady {
		t.Fatalf("Phase = %v before the dialog closes, want PhaseReady", f.Store.Phase)
	}
	f.click(locales.AccountSignInAgain())
	if f.Store.Phase != store.PhaseLogin {
		t.Fatalf("Phase = %v after closing, want PhaseLogin", f.Store.Phase)
	}
	f.Settle()
	f.wantShown(locales.LoginTitle())
	f.wantHidden(locales.AccountPasswordChanged())
}

func TestPasswordSuccessEscapeSignsOut(t *testing.T) {
	f := signedIn(t)
	f.openPasswordDialog()
	fillValid(f)
	f.wantShown(locales.AccountPasswordChanged())
	f.T.Key(0, ui.KeyEscape)
	f.Settle()
	if f.Store.Phase != store.PhaseLogin {
		t.Fatalf("Phase = %v after Escape, want PhaseLogin", f.Store.Phase)
	}
}

func TestPasswordCancelKeepsSession(t *testing.T) {
	f := signedIn(t)
	f.openPasswordDialog()
	f.fill(locales.AccountCurrentPassword(), password)
	f.click(locales.CommonCancel())
	f.wantHidden(locales.AccountChangePasswordDescription())
	if f.Store.Phase != store.PhaseReady {
		t.Fatalf("Phase = %v, want PhaseReady", f.Store.Phase)
	}
	f.openPasswordDialog()
	f.submit()
	f.wantShown(locales.AccountCurrentRequired())
}

func TestSignOutClosesPasswordDialog(t *testing.T) {
	f := signedIn(t)
	f.openPasswordDialog()
	f.Store.Logout()
	f.Settle()
	f.wantHidden(locales.AccountChangePasswordDescription())
	f.wantShown(locales.LoginTitle())
}

func TestMenuSitsEvenlyInTheSidebar(t *testing.T) {
	f := signedIn(t)
	f.openMenu()
	item, ok := f.T.Find(locales.AccountChangePassword())
	if !ok {
		t.Fatalf("first item not found; texts %q", f.T.Texts())
	}
	left, right := item.X, theme.SidebarWidth-theme.SidebarBorder-(item.X+item.W)
	if left-right > 0.5 || right-left > 0.5 {
		t.Fatalf("menu items are %vpx from the sidebar's left edge and %vpx from its right edge, want them even", left, right)
	}
}

func inkSpan(img *image.RGBA, scale, left, right, top, bottom float32) (first, last float32) {
	x0, x1 := int(left*scale)+1, int(right*scale)-2
	y0, y1 := int(top*scale), int(bottom*scale)
	bg := img.RGBAAt(x0, (y0+y1)/2)
	inked := func(x int) bool {
		for y := y0; y <= y1; y++ {
			if img.RGBAAt(x, y) != bg {
				return true
			}
		}
		return false
	}
	lo, hi := x0, x1
	for lo < x1 && !inked(lo) {
		lo++
	}
	for hi > x0 && !inked(hi) {
		hi--
	}
	return float32(lo) / scale, float32(hi+1) / scale
}

func TestMenuRowControlsMirrorTheIconInset(t *testing.T) {
	f := signedIn(t)
	f.openMenu()
	item, ok0 := f.T.Find(locales.AccountChangePassword())
	for _, label := range []string{locales.ArcUserMenuTheme(), locales.ArcUserMenuLanguage(), locales.ArcUserMenuNotifications()} {
		text, ok1 := f.T.Find(label)
		if !ok0 || !ok1 {
			t.Fatalf("menu rows missing; texts %q", f.T.Texts())
		}
		img := f.T.Image()
		scale := float32(img.Bounds().Dx()) / wideW
		mid := text.Y + text.H/2
		first, last := inkSpan(img, scale, item.X, item.X+item.W, mid-item.H/4, mid+item.H/4)
		left, right := first-item.X, item.X+item.W-last
		if left-right > 2 || right-left > 2 {
			t.Fatalf("%s row: icon is %vpx from the menu's left edge, control %vpx from its right edge, want them even", label, left, right)
		}
	}
}
