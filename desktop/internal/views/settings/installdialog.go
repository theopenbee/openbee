package settings

import (
	"slices"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/theopenbee/openbee/desktop/internal/api"
	"github.com/theopenbee/openbee/desktop/internal/kit"
	"github.com/theopenbee/openbee/desktop/internal/l10n"
	"github.com/theopenbee/openbee/desktop/internal/model"
	"github.com/theopenbee/openbee/desktop/internal/theme"
	"github.com/theopenbee/openbee/desktop/locales"
)

const installGap = 20

type installState struct {
	open    *ui.Signal[bool]
	spec    *ui.Signal[string]
	opID    *ui.Signal[string]
	err     *ui.Signal[string]
	sending *ui.Signal[bool]
	gen     int
}

func newInstallState() *installState {
	return &installState{open: ui.NewSignal(false), spec: ui.NewSignal(""), opID: ui.NewSignal(""), err: ui.NewSignal(""), sending: ui.NewSignal(false)}
}

func (st *installState) show() {
	st.reset()
	st.open.Set(true)
}

func (st *installState) reset() {
	st.gen++
	st.spec.Set("")
	st.opID.Set("")
	st.err.Set("")
	st.sending.Set(false)
}

type installProgress struct {
	running, succeeded, failed bool
	pluginID, kind, opErr      string
	created                    time.Time
}

type installResult struct {
	running, succeeded bool
	kind               string
	created            time.Time
}

func (d *Page) installDialog(tk theme.Tokens, st *installState) {
	p := d.s.Plugins()
	ui.Watch(st.open.Get, func(open, _ bool) {
		if !open {
			st.reset()
		}
	})
	progress := ui.NewMemo(func() installProgress {
		id := st.opID.Get()
		d.s.Track()
		var op api.PluginOperation
		if i := slices.IndexFunc(p.Ops.Data, func(o api.PluginOperation) bool { return o.ID == id }); id != "" && i >= 0 {
			op = p.Ops.Data[i]
		}
		v := installProgress{
			running:   op.ID != "" && opPending(op),
			succeeded: op.ID != "" && op.Status == opSucceeded,
			failed:    op.ID != "" && op.Status == opFailed,
			opErr:     op.Error,
			created:   op.CreatedAt,
		}
		if v.succeeded {
			v.pluginID = p.OperationPluginID(op)
		}
		v.kind = d.installedType(v.pluginID)
		return v
	})
	locked := func() bool { v := progress.Get(); return v.running || v.succeeded }
	submit := func() {
		spec := strings.TrimSpace(st.spec.Peek())
		if spec == "" || ui.Untrack(locked) || st.sending.Peek() {
			return
		}
		st.err.Set("")
		st.opID.Set("")
		st.sending.Set(true)
		gen := st.gen
		p.Install(spec, func(created api.PluginOperation, err error) {
			if st.gen != gen {
				return
			}
			st.sending.Set(false)
			if err != nil {
				if err = failure(err); err != nil {
					st.err.Set(l10n.ErrorText(err))
				}
				return
			}
			st.opID.Set(created.ID)
		})
	}
	kit.Dialog(tk, st.open, kit.DialogOpts{
		Title:       locales.PluginsInstallDialogTitle(),
		Description: locales.PluginsInstallDialogDescription(),
		Footer: func() {
			dismiss := func() string {
				if locked() {
					return locales.PluginsInstallDialogClose()
				}
				return locales.CommonCancel()
			}
			kit.Button(tk, dismiss, kit.ButtonOpts{Variant: kit.Secondary, Size: kit.SizeMD}).OnClick(func() { st.open.Set(false) })
			opened := func() bool { return progress.Get().pluginID != "" }
			ui.Show(opened, func() {
				label := func() string {
					if !model.IsChannel(progress.Get().kind) {
						return locales.PluginsInstallDialogView()
					}
					return locales.PluginsInstallDialogConfigure()
				}
				kit.Button(tk, label, kit.ButtonOpts{Variant: kit.Primary, Size: kit.SizeMD}).
					OnClick(func() {
						id := progress.Peek().pluginID
						st.open.Set(false)
						d.Open(SectionPlugins, id)
					})
			}, func() {
				blank := func() bool { return strings.TrimSpace(st.spec.Get()) == "" }
				kit.Button(tk, locales.PluginsInstallDialogSubmit, kit.ButtonOpts{Variant: kit.Primary, Size: kit.SizeMD,
					Loading: st.sending.Get, Disabled: kit.Either(blank, locked)}).OnClick(submit)
			})
		},
	}, func() {
		ui.Column().Style(s.Gap(installGap)).Children(func() {
			label := locales.PluginsInstallDialogSpec()
			kit.Field(tk, label, locales.PluginsInstallDialogSpecHelp(), "", func() {
				kit.TextInput(tk, st.spec, label, locales.PluginsInstallDialogPlaceholder()).OnSubmit(submit).AutoFocus().Disabled(locked)
			})
			result := func() installResult {
				v := progress.Get()
				if !v.running && !v.succeeded {
					return installResult{}
				}
				return installResult{running: v.running, succeeded: v.succeeded, kind: v.kind, created: v.created}
			}
			ui.DynamicOn(result, func(r installResult) {
				switch {
				case r.running:
					kit.OperationProgress(tk, locales.PluginsInstallDialogInstalling(), r.created)
				case r.succeeded:
					hint := locales.PluginsInstallDialogDoneHint()
					switch r.kind {
					case model.PluginEngine:
						hint = locales.PluginsInstallDialogDoneHintEngine()
					case model.PluginAvatar:
						hint = locales.PluginsInstallDialogDoneHintAvatar()
					}
					kit.Alert(tk, kit.AlertOpts{Tone: kit.ToneSuccess, Title: locales.PluginsInstallDialogDone(), Body: hint})
				}
			})
			problem := func() notice {
				if text := st.err.Get(); text != "" {
					return notice{shown: true, text: text}
				}
				if v := progress.Get(); v.failed {
					return notice{shown: true, text: v.opErr}
				}
				return notice{}
			}
			ui.DynamicOn(problem, func(f notice) {
				if f.shown {
					kit.Alert(tk, kit.AlertOpts{Tone: kit.ToneDanger, Title: locales.PluginsInstallDialogFailed(), Body: f.text, Mono: true})
				}
			})
		})
	})
}

func (d *Page) installedType(id string) string {
	if id == "" {
		return model.PluginChannel
	}
	p := d.s.Plugins()
	if i := slices.IndexFunc(p.List.Data, func(s api.PluginStatus) bool { return s.ID == id }); i >= 0 {
		return model.PluginType(p.List.Data[i].Type)
	}
	if entry, listed := catalogEntry(p.Catalog.Data, id); listed {
		return model.PluginType(entry.Category)
	}
	return model.PluginChannel
}
