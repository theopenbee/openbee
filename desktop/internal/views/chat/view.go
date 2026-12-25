package chat

import (
	"reflect"
	"sync"
	"time"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown"
	"github.com/egoist/mygo/ui/video"
	"github.com/theopenbee/openbee/desktop/internal/api"
	"github.com/theopenbee/openbee/desktop/internal/store"
	"github.com/theopenbee/openbee/desktop/internal/theme"
	"github.com/theopenbee/openbee/desktop/internal/views/route"
)

const (
	mountRise     = 4
	mountDuration = 240 * time.Millisecond
	mediumWeight  = 500
	stateIdle     = "idle"
	stateRunning  = "running"
)

var (
	easeEnter    = ui.CubicBezier(0.16, 1, 0.3, 1)
	easeStandard = ui.CubicBezier(0.22, 1, 0.36, 1)
	colorFade    = ui.Animation{Duration: 150 * time.Millisecond, Ease: easeStandard}
	fadeColors   = ui.Animate(&ui.Transition{Animation: colorFade, Colors: true})
	fadeOpacity  = ui.Animate(&ui.Transition{Animation: colorFade, Opacity: true})
	fadeLook     = ui.Animate(&ui.Transition{Animation: colorFade, Colors: true, Opacity: true})
	fadePose     = ui.Animate(&ui.Transition{Animation: colorFade, Colors: true, Pose: true})
	fillParent   = s.Of(s.Position(s.Absolute), s.Top(0), s.Right(0), s.Bottom(0), s.Left(0))
)

type View struct {
	s           *store.Store
	nav         route.Nav
	togglePanel func(cid string)
	md          *ui.Signal[*markdownSet]
	loads       *imageLoads
	images      *imageCache
	mediaGen    uint64
	media       *ui.Signal[uint64]
	link        linkState
	table       tableModal
	light       *lightboxState
	copying     imageCopy
	preview     previewState
	previews    map[string]*previewLoad
	player      *playerState
	playerGen   uint64
	openVideo   func(url string) (*ui.VideoPlayer, error)
	newPage     func(html string, open func(url string)) (ui.NativeWebView, func(), error)
	photos      *photoLoads
	opening     map[string]bool
	openPath    func(path string) error
	reveal      func(path string) error
	convs       map[string]*convState
	save        func(name string, data []byte) (string, error)
	pick        func() ([]string, error)
	step        func(dir int)
	detached    bool
	gone        func()
	post        poster
}

type poster struct {
	mu sync.Mutex
	fn func(func())
}

func (p *poster) set(fn func(func())) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.fn = fn
}

func (p *poster) post(fn func()) {
	p.mu.Lock()
	post := p.fn
	p.mu.Unlock()
	if post != nil {
		post(fn)
	}
}

type convState struct {
	expanded  *ui.Set[string]
	reset     resetState
	refetched bool
	moreSpace *ui.Signal[bool]
	held      *ui.Signal[string]
	scroll    *ui.ScrollState
	list      *ui.ListElement[logItem, string]
	composer  *composerState
	steps     map[store.BlockKey]*ui.Signal[int]
	forms     map[store.BlockKey]*formDraft
}

func newConvState() *convState {
	return &convState{
		expanded:  ui.NewSet[string](),
		reset:     newResetState(),
		moreSpace: ui.NewSignal(false),
		held:      ui.NewSignal(""),
		scroll:    ui.NewScrollState(),
		composer:  newComposerState(),
	}
}

func (cs *convState) clear() {
	cs.expanded.Clear()
	cs.reset.close()
	cs.refetched = false
	cs.moreSpace.Set(false)
	cs.held.Set("")
	cs.composer.clear()
	cs.steps = nil
	cs.forms = nil
}

func (cs *convState) scrollToEnd() {
	if cs.list != nil {
		cs.list.ScrollToEnd()
	}
}

func New(s *store.Store, nav route.Nav, togglePanel func(cid string)) *View {
	v := &View{s: s, nav: nav, togglePanel: togglePanel, convs: map[string]*convState{}, save: saveWithDialog,
		openPath: mygo.Shell.OpenPath, reveal: revealInFolder, pick: pickWithDialog, openVideo: video.OpenURL, newPage: newHTMLPage,
		media: ui.NewSignal(uint64(0)), link: newLinkState(), table: newTableModal(), light: newLightboxState(),
		copying: newImageCopy(), preview: newPreviewState(), player: newPlayerState()}
	v.md = ui.NewSignalFunc[*markdownSet](nil, nil)
	v.resetMedia()
	s.OnSessionReset(func() {
		for _, cs := range v.convs {
			cs.clear()
		}
		v.closeOverlays()
		v.resetMedia()
	})
	s.OnResync(func() {
		v.recycleMarkdown(true)
		v.photos.retryFailed()
		v.mediaChanged()
	})
	return v
}

func NewDetached(s *store.Store, nav route.Nav, gone func()) *View {
	v := New(s, nav, nil)
	v.detached, v.gone = true, gone
	return v
}

func (v *View) OnStep(fn func(dir int)) {
	v.step = fn
}

func (v *View) StartOver(cid string) {
	v.state(cid).reset.show()
}

func (v *View) FocusComposer(cid string) {
	v.state(cid).composer.focusNow()
}

func (v *View) closeOverlays() {
	v.link.open.Set(false)
	v.table.open.Set(false)
	v.light.open.Set(false)
	v.preview.open.Set(false)
	v.closePlayer()
}

func revealInFolder(path string) error {
	mygo.Shell.ShowItemInFolder(path)
	return nil
}

func (v *View) Markdown() *markdown.Options {
	return v.md.Peek().full
}

func (v *View) mediaChanged() {
	v.media.Update(func(n uint64) uint64 { return n + 1 })
}

func (v *View) resetMedia() {
	v.mediaGen++
	v.images = newImageCache(v.mediaImages(v.mediaGen), fetchExternalImage)
	v.photos, v.opening, v.previews = newPhotoLoads(), map[string]bool{}, map[string]*previewLoad{}
	v.copying.reset()
	if v.loads != nil {
		v.loads.release()
	}
	v.useMarkdown(newImageLoads(nil, v.imageLoaded))
	v.mediaChanged()
}

func (v *View) imageLoaded() {
	v.post.post(func() { v.recycleMarkdown(false) })
}

func (v *View) recycleMarkdown(retryFailed bool) {
	if v.loads.due(retryFailed) {
		old := v.loads
		v.useMarkdown(newImageLoads(old, v.imageLoaded))
		old.release()
	}
}

func (v *View) useMarkdown(loads *imageLoads) {
	v.loads = loads
	v.md.Set(newMarkdown(v, loads))
}

func (v *View) state(cid string) *convState {
	if cs, ok := v.convs[cid]; ok {
		return cs
	}
	cs := newConvState()
	v.convs[cid] = cs
	return cs
}

func (v *View) everyChange(fn func()) {
	ui.WatchFunc(func() struct{} { v.s.Track(); return struct{}{} }, func(struct{}, struct{}) { fn() }, nil)
}

func (v *View) View(cid string, panel func() route.Panel) {
	c := ui.Current()
	v.post.set(c.Post)
	tk := theme.Adaptive()
	cs := v.state(cid)
	ui.OnCleanup(v.closeOverlays)
	v.everyChange(func() { v.resolve(cid, cs) })
	ready := ui.NewMemo(store.Get(v.s, func() bool { return v.resolved(cid) }))
	ui.Show(ready.Get, func() {
		v.pane(tk, cid, cs, panel)
	}, func() {
		ui.Column().Style(s.Grow(1), s.MinHeight(0)).Children(func() {
			v.headerBar(tk, nil)
			logSkeleton(tk)
		})
	})
}

type pane struct {
	cid    string
	worker *ui.Memo[api.Worker]
	ch     *store.Chat
	cs     *convState
}

func (p pane) bee() bool {
	return p.worker == nil
}

func (v *View) pane(tk theme.Tokens, cid string, cs *convState, panel func() route.Panel) {
	ch := v.s.Chat(cid)
	p := pane{cid: cid, ch: ch, cs: cs}
	if id, isWorker := api.ConversationWorkerID(cid); isWorker {
		p.worker = ui.NewMemoFunc(store.Get(v.s, func() api.Worker {
			w, _ := v.s.Worker(id)
			return w
		}), func(a, b api.Worker) bool { return reflect.DeepEqual(a, b) })
	}
	ch.Ensure()
	ch.MarkRead(0)
	v.everyChange(ch.Ensure)
	shown := ui.Keyframes([]ui.Keyframe{{At: 0, Value: 0}, {At: mountDuration, Value: 1, Ease: easeEnter}})
	rise := ui.Keyframes([]ui.Keyframe{{At: 0, Value: mountRise}, {At: mountDuration, Value: 0, Ease: easeEnter}})
	ui.Column().Style(s.Grow(1), s.MinHeight(0), ui.LiveOpacity(shown), ui.LivePose(ui.AnimatedPose{Y: rise})).Children(func() {
		v.header(tk, p, func() bool { return panel().Mode == route.ModeWorker })
		v.notificationHint(tk)
		v.log(tk, p)
		v.connectionBanner(tk)
		v.activityBar(tk, p)
		v.composer(tk, p)
		v.resetDialog(tk, p)
		v.lightbox(tk)
		v.textPreview(tk)
		v.mediaPlayer(tk)
		v.tableDialog(tk)
		v.linkDialog(tk)
	})
}

func (v *View) resolved(cid string) bool {
	id, isWorker := api.ConversationWorkerID(cid)
	if !isWorker {
		return isBee(cid)
	}
	if !v.s.Workers.Loaded {
		return false
	}
	_, found := v.s.Worker(id)
	return found
}

func (v *View) resolve(cid string, cs *convState) {
	id, isWorker := api.ConversationWorkerID(cid)
	if !isWorker {
		return
	}
	workers := v.s.Workers
	workers.Ensure()
	if !workers.Loaded {
		return
	}
	if _, found := v.s.Worker(id); found {
		cs.refetched = false
		return
	}
	switch {
	case !cs.refetched:
		cs.refetched = true
		workers.Invalidate()
	case !workers.Loading && workers.Err == nil:
		cs.refetched = false
		if v.detached {
			v.gone()
		} else {
			v.nav.Replace(route.Chat(api.BeeConversation))
		}
	}
}

func (v *View) activity(cid string) api.ConversationActivity {
	act := v.serverActivity(cid)
	if isBee(cid) && act.State == stateIdle && v.s.Chat(cid).BeeBusy {
		return api.ConversationActivity{State: stateRunning}
	}
	return act
}

func (v *View) serverActivity(cid string) api.ConversationActivity {
	return v.s.Activity(cid)
}

func isBee(cid string) bool {
	return cid == api.BeeConversation
}
