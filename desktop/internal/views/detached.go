package views

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/theopenbee/openbee/desktop/internal/api"
	"github.com/theopenbee/openbee/desktop/internal/kit"
	"github.com/theopenbee/openbee/desktop/internal/store"
	"github.com/theopenbee/openbee/desktop/internal/theme"
	"github.com/theopenbee/openbee/desktop/internal/views/chat"
	"github.com/theopenbee/openbee/desktop/internal/views/route"
	"github.com/theopenbee/openbee/desktop/locales"
)

type DetachedOptions struct {
	ShowMain func()
	Close    func()
	SetTitle func(title string)
}

type Detached struct {
	s     *store.Store
	cid   string
	chat  *chat.View
	o     DetachedOptions
	title string
}

type mainNav struct {
	nav  route.Nav
	show func()
}

func (n mainNav) Push(target string) {
	n.show()
	n.nav.Push(target)
}

func (n mainNav) Replace(target string) {
	n.show()
	n.nav.Replace(target)
}

func (n mainNav) Path() string             { return n.nav.Path() }
func (n mainNav) Query(name string) string { return n.nav.Query(name) }

func (r *Root) NewDetached(cid string, o DetachedOptions) *Detached {
	nav := mainNav{nav: r.router, show: o.ShowMain}
	return &Detached{s: r.s, cid: cid, chat: chat.NewDetached(r.s, nav, o.Close), o: o}
}

func (d *Detached) Close() {
	d.chat.StopMedia()
}

func (d *Detached) Title() string {
	id, isWorker := api.ConversationWorkerID(d.cid)
	if !isWorker {
		return locales.ChatBeeLabel()
	}
	if w, ok := d.s.Worker(id); ok {
		return w.Name
	}
	return ""
}

func (d *Detached) View() {
	theme.Install()
	tk := theme.Adaptive()
	ready := ui.NewMemo(store.Get(d.s, func() bool { return d.s.Phase == store.PhaseReady }))
	ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Background(tk.Background), style.TextColor(tk.Foreground)).Children(func() {
		ui.Show(ready.Get, func() {
			d.chat.View(d.cid, func() route.Panel { return route.Panel{} })
		})
	})
	ui.Watch(store.Get(d.s, d.Title), func(title, _ string) {
		if title != "" && title != d.title {
			d.title = title
			if d.o.SetTitle != nil {
				d.o.SetTitle(title)
			}
		}
	})
	kit.ShowToastsWhen(tk, func() bool {
		d.s.Track()
		if d.s.FocusedDetached() != d.cid {
			return false
		}
		d.s.PruneToasts()
		return true
	}, &d.s.Toasts)
}
