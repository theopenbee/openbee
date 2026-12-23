package execution

import (
	"net/http"
	"reflect"
	"strconv"
	"strings"
	"time"

	"github.com/egoist/mygo/i18n"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/theopenbee/openbee/desktop/internal/api"
	"github.com/theopenbee/openbee/desktop/internal/icons"
	"github.com/theopenbee/openbee/desktop/internal/kit"
	"github.com/theopenbee/openbee/desktop/internal/l10n"
	"github.com/theopenbee/openbee/desktop/internal/model"
	"github.com/theopenbee/openbee/desktop/internal/store"
	"github.com/theopenbee/openbee/desktop/internal/theme"
	"github.com/theopenbee/openbee/desktop/internal/views/route"
	"github.com/theopenbee/openbee/desktop/locales"
)

const (
	sectionGap       = 24
	summaryGap       = 12
	summaryBelow     = 20
	identityGap      = 10
	metaGapX         = 12
	metaGapY         = 4
	metaIconGap      = 6
	engineGlyph      = 14
	liveDot          = 6
	liveRing         = 2
	liveFade         = 0.6
	textSize         = 14
	metaSize         = 12
	mediumWeight     = 500
	instructionLines = 3
	footerTop        = 16
	stateGap         = 12
	runJoin          = " · "
	stepsUnsupported = "transcript_unsupported"
	stepsUnavailable = "engine_unavailable"
	stepsLogMissing  = "log_missing"
)

var livePing = ui.CubicBezier(0, 0, 0.2, 1)

type Prose func(text string)

type Panel struct {
	s     *store.Store
	nav   route.Nav
	prose Prose
}

type runState int

const (
	runLoading runState = iota
	runLoaded
	runFailed
	runMissing
)

type identity int

const (
	identityUnknown identity = iota
	identityBee
	identityWorker
)

type metaKey struct {
	engine    string
	started   int64
	status    string
	completed int64
	finished  bool
}

type noticeKey struct {
	stepsError string
	empty      bool
	running    bool
}

func New(s *store.Store, nav route.Nav, prose Prose) *Panel {
	return &Panel{s: s, nav: nav, prose: prose}
}

func Duration(ms int64) string {
	d := model.SplitDuration(ms)
	switch {
	case d.Hours > 0 && d.Minutes > 0:
		return locales.ExecutionHoursMinutes(strconv.Itoa(d.Hours), strconv.Itoa(d.Minutes))
	case d.Hours > 0:
		return locales.ExecutionHours(d.Hours)
	case d.Minutes > 0 && d.Seconds > 0:
		return locales.ExecutionMinutesSeconds(strconv.Itoa(d.Minutes), strconv.Itoa(d.Seconds))
	case d.Minutes > 0:
		return locales.ExecutionMinutes(d.Minutes)
	}
	return locales.ExecutionSeconds(d.Seconds)
}

func StatusLabel(status string) string {
	switch status {
	case model.ExecutionRunning:
		return locales.ExecutionStatusRunning()
	case model.ExecutionCompleted:
		return locales.ExecutionStatusCompleted()
	case model.ExecutionFailed:
		return locales.ExecutionStatusFailed()
	}
	return status
}

func RunLabel(run api.ExecutionSummary, latest bool) string {
	label := StatusLabel(run.Status)
	if latest {
		label = locales.ExecutionLatest() + label
	}
	if run.CompletedAt == nil {
		return label
	}
	return label + runJoin + locales.ExecutionTook(Duration(*run.CompletedAt-run.StartedAt))
}

func statusTone(status string) kit.Tone {
	switch status {
	case model.ExecutionRunning:
		return kit.ToneInfo
	case model.ExecutionCompleted:
		return kit.ToneSuccess
	case model.ExecutionFailed:
		return kit.ToneDanger
	}
	return kit.ToneNeutral
}

func (p *Panel) View(conversationID string, panel func() route.Panel) {
	tk := theme.Adaptive()
	param := route.Param(conversationID)
	ui.DynamicOn(func() string {
		if pn := panel(); pn.Mode == route.ModeRun {
			return pn.Run
		}
		return ""
	}, func(run string) {
		if run != "" {
			p.run(tk, param, run)
		}
	})
}

func (p *Panel) everyChange(fn func()) {
	ui.WatchFunc(func() struct{} {
		p.s.Track()
		return struct{}{}
	}, func(struct{}, struct{}) { fn() }, nil)
}

func (p *Panel) run(tk theme.Tokens, param, id string) {
	res := ui.NewSignal(p.s.Execution(id))
	p.everyChange(func() {
		r := p.s.Execution(id)
		res.Set(r)
		r.Ensure()
	})
	state := ui.NewMemo(func() runState {
		p.s.Track()
		r := res.Get()
		switch {
		case api.IsStatus(r.Err, http.StatusNotFound):
			return runMissing
		case r.Loaded:
			return runLoaded
		case r.Err != nil:
			return runFailed
		}
		return runLoading
	})
	ui.Column().Style(style.MinWidth(0), style.Gap(sectionGap)).Children(func() {
		ui.DynamicOn(state.Get, func(st runState) {
			switch st {
			case runMissing:
				ui.Text(locales.ExecutionNotFound()).Style(style.FontSize(textSize), style.TextColor(tk.TextSecondary))
			case runLoaded:
				data := ui.NewMemoFunc(func() api.ExecutionDetail {
					p.s.Track()
					return res.Get().Data
				}, func(a, b api.ExecutionDetail) bool { return reflect.DeepEqual(a, b) })
				p.detail(tk, param, id, data)
			case runFailed:
				ui.Column().Style(style.Align(style.Start), style.Gap(stateGap)).Children(func() {
					ui.Text(locales.CommonLoadError()).Style(style.FontSize(textSize), style.TextColor(tk.TextSecondary))
					loading := store.Get(p.s, func() bool { return res.Get().Loading })
					kit.Button(tk, locales.CommonRetry(), kit.ButtonOpts{Variant: kit.Secondary, Size: kit.SizeSM, Loading: loading}).
						OnClick(func() { res.Peek().Invalidate() })
				})
			default:
				ui.Text(locales.ExecutionLoading()).Style(style.FontSize(textSize), style.TextColor(tk.TextSecondary)).Role(ui.RoleStatus)
			}
		})
	})
}

func (p *Panel) detail(tk theme.Tokens, param, id string, data *ui.Memo[api.ExecutionDetail]) {
	steps := ui.NewMemoFunc(func() []api.ExecutionStep { return model.KnownSteps(data.Get().Steps) }, stepsEqual)
	running := ui.NewMemo(func() bool { return data.Get().Status == model.ExecutionRunning })
	failure := ui.NewMemo(func() string {
		if e := data.Get(); e.Status == model.ExecutionFailed {
			return e.Error
		}
		return ""
	})
	p.summary(tk, param, id, data)
	ui.DynamicOn(func() noticeKey {
		e := data.Get()
		return noticeKey{stepsError: e.StepsError, empty: len(steps.Get()) == 0, running: running.Get()}
	}, func(k noticeKey) { notice(tk, k) })
	ui.Show(func() bool { return len(steps.Get()) > 0 || failure.Get() != "" }, func() {
		p.timeline(tk, steps, running, failure)
	})
	footer(tk, running, steps)
}

func stepsEqual(a, b []api.ExecutionStep) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func (p *Panel) summary(tk theme.Tokens, param, id string, data *ui.Memo[api.ExecutionDetail]) {
	p.everyChange(p.s.Workers.Ensure)
	worker := func() (api.Worker, bool) {
		p.s.Track()
		return p.s.Worker(data.Get().WorkerID)
	}
	who := ui.NewMemo(func() identity {
		if model.IsBeeRun(data.Get()) {
			return identityBee
		}
		if _, known := worker(); known {
			return identityWorker
		}
		return identityUnknown
	})
	ui.Column().Style(style.MinWidth(0), style.Gap(summaryGap), style.Padding(0, 0, summaryBelow, 0), style.BorderColor(tk.Border), style.BorderWidth(0, 0, 1, 0)).Children(func() {
		ui.Row().Style(style.MinWidth(0), style.Align(style.Center), style.Gap(identityGap)).Children(func() {
			name := style.Of(style.FontSize(textSize), style.FontWeight(style.Weight(mediumWeight)), style.TextColor(tk.Foreground), style.SingleLine(true), style.Grow(1), style.MinWidth(0))
			ui.DynamicOn(who.Get, func(k identity) {
				switch k {
				case identityBee:
					kit.BeeAvatar(tk, kit.AvatarSM)
					ui.Text(locales.ChatBeeLabel()).Style(name)
				case identityWorker:
					kit.WorkerAvatar(tk, func() kit.AvatarData {
						w, _ := worker()
						return kit.AvatarData{ID: w.ID, Name: w.Name, Status: w.Status, Image: p.s.AvatarImage(w.Avatar)}
					}, kit.AvatarSM, false)
					ui.Text(func() string {
						w, _ := worker()
						return w.Name
					}).Style(name)
				default:
					kit.UnknownAvatar(tk, kit.AvatarSM)
					ui.Text(locales.ChatDeletedWorker()).Style(name)
				}
			})
			ui.DynamicOn(func() string { return data.Get().Status }, func(status string) {
				kit.SmallBadge(tk, StatusLabel(status), statusTone(status))
			})
		})
		ui.DynamicOn(func() string { return model.PlainInstruction(data.Get().Instruction) }, func(instruction string) {
			if instruction != "" {
				ui.Text(instruction).Style(style.FontSize(textSize), style.TextColor(tk.Foreground), style.MaxLines(instructionLines))
			}
		})
		p.meta(tk, data)
		runs := ui.NewMemoFunc(func() []api.ExecutionSummary { return model.SwitcherRuns(data.Get()) }, runsEqual)
		ui.Show(func() bool { return len(runs.Get()) > 1 }, func() {
			p.switcher(tk, param, id, runs)
		})
	})
}

func runsEqual(a, b []api.ExecutionSummary) bool {
	return reflect.DeepEqual(a, b)
}

func (p *Panel) meta(tk theme.Tokens, data *ui.Memo[api.ExecutionDetail]) {
	ui.Row().Style(style.Wrap(true), style.MinWidth(0), style.Align(style.Center), style.GapX(metaGapX), style.GapY(metaGapY), style.FontSize(metaSize), style.TextColor(tk.TextSecondary), style.FontFeatures("tnum")).Children(func() {
		ui.DynamicOn(func() string { return data.Get().Engine }, func(engine string) {
			if engine == "" {
				return
			}
			info := ui.NewMemoFunc(func() api.EngineInfo {
				p.s.Track()
				return model.FindEngine(p.s.EnabledEngines(), engine)
			}, func(a, b api.EngineInfo) bool { return reflect.DeepEqual(a, b) })
			ui.Row().Style(style.MinWidth(0), style.Align(style.Center), style.Gap(metaIconGap)).Children(func() {
				ui.Icon(func() *ui.SVG { return icons.Engine(info.Get().Icon) }).Style(style.Width(engineGlyph), style.Height(engineGlyph), style.NoShrink(true))
				ui.Text(func() string { return l10n.EngineName(info.Get()) }).Style(style.SingleLine(true), style.MinWidth(0))
			})
		})
		ui.DynamicOn(func() metaKey {
			e := data.Get()
			k := metaKey{started: e.StartedAt, status: e.Status}
			if e.CompletedAt != nil {
				k.completed, k.finished = *e.CompletedAt, true
			}
			return k
		}, func(k metaKey) { runTimes(tk, k) })
		ui.DynamicOn(func() api.ExecutionUsage {
			if u := data.Get().Usage; u != nil {
				return *u
			}
			return api.ExecutionUsage{}
		}, func(u api.ExecutionUsage) { tokenUsage(tk, u) })
	})
}

func tokenUsage(tk theme.Tokens, u api.ExecutionUsage) {
	if u.TotalTokens <= 0 {
		return
	}
	total := ui.Text(func() string {
		return locales.ExecutionTokens(int(u.TotalTokens), model.CompactCount(u.TotalTokens, i18n.Locale()))
	}).Style(style.SingleLine(true))
	kit.Tooltip(tk, total, func() string { return UsageBreakdown(u) })
}

func UsageBreakdown(u api.ExecutionUsage) string {
	return strings.Join([]string{
		locales.ExecutionUsageInput() + " " + model.GroupedCount(u.InputTokens),
		locales.ExecutionUsageOutput() + " " + model.GroupedCount(u.OutputTokens),
		locales.ExecutionUsageCacheRead() + " " + model.GroupedCount(u.CacheReadTokens),
		locales.ExecutionUsageCacheWrite() + " " + model.GroupedCount(u.CacheCreationTokens),
	}, "\n")
}

func runTimes(tk theme.Tokens, k metaKey) {
	c := ui.Current()
	run := api.ExecutionSummary{StartedAt: k.started, Status: k.status}
	if k.finished {
		completed := k.completed
		run.CompletedAt = &completed
	}
	running := k.status == model.ExecutionRunning
	now := func() time.Time { return c.Now() }
	if running {
		clock := kit.Clock(func(at time.Time) time.Duration { return untilNextSecond(time.UnixMilli(k.started), at) })
		now = clock.Get
	}
	ui.Text(func() string {
		return locales.ExecutionStartedAt(model.MessageTime(k.started, now(), i18n.Locale()))
	}).Style(style.SingleLine(true))
	_, ok := model.RunSpan(run, c.Now())
	switch {
	case !ok:
	case running:
		ui.Row().Style(style.Align(style.Center), style.Gap(metaIconGap)).Children(func() {
			live(tk)
			ui.Text(func() string {
				span, _ := model.RunSpan(run, now())
				return locales.ExecutionElapsed(Duration(span))
			}).Style(style.SingleLine(true))
		})
	default:
		span, _ := model.RunSpan(run, c.Now())
		ui.Text(locales.ExecutionTook(Duration(span))).Style(style.SingleLine(true))
	}
}

func untilNextSecond(started, now time.Time) time.Duration {
	if started.IsZero() || now.Before(started) {
		return time.Second
	}
	return time.Second - now.Sub(started)%time.Second
}

func live(tk theme.Tokens) {
	ping := kit.Forever(time.Second, livePing)
	ui.Box().Style(style.Width(liveDot), style.Height(liveDot), style.NoShrink(true), style.Radius(theme.RadiusPill), style.Background(tk.Success)).Children(func() {
		ui.Box().Style(
			style.Position(style.Absolute), style.Top(0), style.Right(0), style.Bottom(0), style.Left(0),
			style.Radius(theme.RadiusPill), style.Background(tk.Success),
			ui.LiveOpacity(func() float32 { return liveFade * (1 - ping.Get()) }),
			ui.LivePose(func() style.Transform { return style.Transform{Scale: 1 + liveRing*ping.Get()} }),
		)
	})
}

func (p *Panel) switcher(tk theme.Tokens, param, current string, runs *ui.Memo[[]api.ExecutionSummary]) {
	c := ui.Current()
	options := func() []kit.SelectOption {
		list := runs.Get()
		now, lang := c.Now(), i18n.Locale()
		out := make([]kit.SelectOption, len(list))
		for i, run := range list {
			out[i] = kit.SelectOption{Value: run.ID, Text: locales.ExecutionRunOption(model.MessageTime(run.StartedAt, now, lang), StatusLabel(run.Status))}
		}
		return out
	}
	chosen := ui.NewSignal(current)
	ui.Watch(chosen.Get, func(v, _ string) {
		if v != current {
			p.nav.Replace(route.ChatRun(param, v))
		}
	})
	ui.Column().Style(style.MinWidth(0)).Children(func() {
		kit.Select(tk, chosen, locales.ExecutionRuns(), options, "")
	})
}

func notice(tk theme.Tokens, k noticeKey) {
	switch {
	case k.stepsError != "":
		tone, title := kit.ToneWarning, locales.ExecutionStepsErrorTranscriptFailed()
		switch k.stepsError {
		case stepsUnsupported:
			tone, title = kit.ToneInfo, locales.ExecutionStepsErrorTranscriptUnsupported()
		case stepsUnavailable:
			title = locales.ExecutionStepsErrorEngineUnavailable()
		case stepsLogMissing:
			tone, title = kit.ToneInfo, locales.ExecutionStepsErrorLogMissing()
		}
		kit.Alert(tk, kit.AlertOpts{Tone: tone, Title: title})
	case !k.empty:
	case k.running:
		kit.Shimmer(locales.ExecutionWaiting())
	default:
		ui.Text(locales.ExecutionNoSteps()).Style(style.FontSize(textSize), style.TextColor(tk.TextSecondary))
	}
}

func footer(tk theme.Tokens, running *ui.Memo[bool], steps *ui.Memo[[]api.ExecutionStep]) {
	ui.Show(func() bool { return running.Get() || len(steps.Get()) > 0 }, func() {
		ui.Column().Style(style.MinWidth(0), style.Padding(footerTop, 0, 0, 0), style.BorderColor(tk.Border), style.BorderWidth(1, 0, 0, 0)).Children(func() {
			ui.Text(func() string {
				if running.Get() {
					return locales.ExecutionLive()
				}
				count, tools := model.StepStats(steps.Get())
				return locales.ExecutionStepCount(locales.ExecutionSteps(count), locales.ExecutionToolCalls(tools))
			}).Style(style.FontSize(metaSize), style.TextColor(tk.TextMuted))
		})
	})
}
