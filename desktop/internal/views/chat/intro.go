package chat

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/theopenbee/openbee/desktop/internal/api"
	"github.com/theopenbee/openbee/desktop/internal/kit"
	"github.com/theopenbee/openbee/desktop/internal/store"
	"github.com/theopenbee/openbee/desktop/internal/theme"
	"github.com/theopenbee/openbee/desktop/locales"
)

const (
	introGap       = 20
	introPadY      = 40
	introTextGap   = 8
	introNameSize  = 22
	introWidth     = 448
	introDescLines = 4
)

func (v *View) workerIntro(tk theme.Tokens, worker *ui.Memo[api.Worker]) {
	name := func() string { return worker.Get().Name }
	description := func() string { return worker.Get().Description }
	ui.Column().Style(s.Align(s.Center), s.Gap(introGap), s.Padding(introPadY, 0, introPadY, 0)).Children(func() {
		kit.WorkerAvatar(tk, func() kit.AvatarData {
			w := worker.Get()
			return kit.AvatarData{ID: w.ID, Name: w.Name, Status: w.Status, Image: store.Get(v.s, func() ui.ImageSource { return v.s.AvatarImage(w.Avatar) })()}
		}, kit.AvatarXL, false)
		ui.Column().Style(s.Align(s.Center), s.Gap(introTextGap), s.MaxWidth(introWidth)).Children(func() {
			ui.Text(name).Style(s.FontSize(introNameSize), s.FontWeight(s.Weight(mediumWeight)), s.TextColor(tk.Foreground), s.TextAlign(s.Center)).
				Role(ui.RoleHeading).Level(2)
			ui.Show(func() bool { return description() != "" }, func() {
				ui.Text(description).Style(s.FontSize(bodySize), s.TextColor(tk.TextSecondary), s.TextAlign(s.Center), s.MaxLines(introDescLines))
			})
		})
		ui.Text(func() string { return locales.ChatEmptyWorker(name()) }).Style(s.FontSize(bodySize), s.TextColor(tk.TextMuted), s.TextAlign(s.Center), s.MaxWidth(introWidth))
	})
}
