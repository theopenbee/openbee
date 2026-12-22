package worker

import (
	"slices"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/theopenbee/openbee/desktop/internal/api"
	"github.com/theopenbee/openbee/desktop/internal/kit"
	"github.com/theopenbee/openbee/desktop/internal/model"
	"github.com/theopenbee/openbee/desktop/internal/theme"
	"github.com/theopenbee/openbee/desktop/locales"
)

const (
	permissionsGap = 16
	scopeRowMin    = 64
	scopeRowPadY   = 16
	scopeRowPadX   = 24
)

type scopeRow struct {
	id                 string
	title, description func() string
}

var scopeRows = []scopeRow{
	{id: "read:workers", title: locales.ScopesReadWorkersTitle, description: locales.ScopesReadWorkersDescription},
	{id: "read:tasks", title: locales.ScopesReadTasksTitle, description: locales.ScopesReadTasksDescription},
	{id: "read:messages", title: locales.ScopesReadMessagesTitle, description: locales.ScopesReadMessagesDescription},
}

type permissionsState struct {
	scopes *ui.Signal[[]string]
	saving *ui.Signal[bool]
	err    *ui.Signal[error]
}

func scopeSwitch(scopes *ui.Signal[[]string], scope string) *ui.Signal[bool] {
	on := ui.NewSignal(slices.Contains(scopes.Peek(), scope))
	ui.Watch(func() bool { return slices.Contains(scopes.Get(), scope) }, func(v, _ bool) { on.Set(v) })
	return on
}

func (p *Panel) permissions(tk theme.Tokens, id string, w func() api.Worker) {
	ps := &permissionsState{
		scopes: ui.NewSignalFunc(model.ParseScopes(ui.Untrack(w).PermissionScopes), slices.Equal),
		saving: ui.NewSignal(false),
		err:    newError(),
	}
	ui.Watch(func() string { return w().PermissionScopes }, func(v, _ string) { ps.scopes.Set(model.ParseScopes(v)) })
	ui.Column().Style(style.MinWidth(0), style.Gap(permissionsGap)).Label(locales.WorkerDetailPermissions()).Children(func() {
		errorAlert(tk, locales.WorkerDetailPermissionsSaveError(), ps.err)
		card(tk).Children(func() {
			for i, scope := range scopeRows {
				on := scopeSwitch(ps.scopes, scope.id)
				kit.SwitchRow(tk, on, scope.title(), scope.description(), ps.saving.Get).
					Style(style.MinHeight(scopeRowMin), style.Padding(scopeRowPadY, scopeRowPadX), style.When(i > 0, style.BorderWidth(1, 0, 0, 0), style.BorderColor(tk.BorderSubtle))).
					OnChange(func() { p.toggleScope(ps, id, scope.id, on.Peek()) })
			}
		})
	})
}

func (p *Panel) toggleScope(ps *permissionsState, id, scope string, on bool) {
	prev := ps.scopes.Peek()
	next := slices.DeleteFunc(slices.Clone(prev), func(s string) bool { return s == scope })
	if on {
		next = append(slices.Clone(prev), scope)
	}
	ps.scopes.Set(next)
	ps.saving.Set(true)
	ps.err.Set(nil)
	joined := model.JoinScopes(next)
	p.s.UpdateWorker(id, api.UpdateWorkerRequest{PermissionScopes: &joined}, func(_ api.Worker, err error) {
		ps.saving.Set(false)
		if err != nil {
			ps.scopes.Set(prev)
			ps.err.Set(failure(err))
		}
	})
}
