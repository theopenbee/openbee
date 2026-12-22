package settings

import (
	"context"
	"errors"
	"net/http"
	"strconv"

	"github.com/egoist/mygo/i18n"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/theopenbee/openbee/desktop/internal/api"
	"github.com/theopenbee/openbee/desktop/internal/kit"
	"github.com/theopenbee/openbee/desktop/internal/l10n"
	"github.com/theopenbee/openbee/desktop/internal/model"
	"github.com/theopenbee/openbee/desktop/internal/store"
	"github.com/theopenbee/openbee/desktop/internal/theme"
	"github.com/theopenbee/openbee/desktop/locales"
)

const (
	tabMarket = iota
	tabInstalled
)

const (
	containerXL   = 576
	container3XL  = 768
	container4XL  = 896
	pluginsGap    = 24
	pluginsBarGap = 12
	textSize      = 14
	metaSize      = 12
	noValue       = "–"
	versionPrefix = "v"
	stateNoConfig = "not_configured"
	opSucceeded   = "succeeded"
	opFailed      = "failed"
)

type loadState struct {
	failed   bool
	notFound bool
	err      string
	loaded   bool
}

func loadOf[T any](st *store.Store, r *store.Resource[T]) *ui.Memo[loadState] {
	return ui.NewMemo(store.Get(st, func() loadState {
		if r.Err != nil {
			return loadState{failed: true, notFound: api.IsStatus(r.Err, http.StatusNotFound), err: l10n.ErrorText(r.Err)}
		}
		return loadState{loaded: r.Loaded}
	}))
}

func loading[T any](st *store.Store, r *store.Resource[T]) func() bool {
	return store.Get(st, func() bool { return r.Loading })
}

func (d *Page) plugins(tk theme.Tokens, pluginID string) {
	if pluginID != "" {
		d.pluginDetail(tk, pluginID)
		return
	}
	p := d.s.Plugins()
	d.ensure(p.List.Ensure, p.Ops.Ensure)
	install := newInstallState()
	ui.Column().Style(s.MinWidth(0), s.Gap(pluginsGap)).Children(func() {
		d.pluginsBar(tk, install)
		ui.DynamicOn(d.pluginsTab.Get, func(tab int) {
			ui.Column().Style(s.MinWidth(0)).Children(func() {
				if tab == tabInstalled {
					d.installedTab(tk)
				} else {
					d.marketTab(tk)
				}
			})
		})
		d.installDialog(tk, install)
	})
}

func (d *Page) pluginsBar(tk theme.Tokens, install *installState) {
	list := d.s.Plugins().List
	count := store.Get(d.s, func() string {
		if list.Loaded {
			return strconv.Itoa(len(list.Data))
		}
		return ""
	})
	ui.Row().Style(s.MinWidth(0), s.Wrap(true), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Gap(pluginsBarGap)).Children(func() {
		ui.DynamicOn(count, func(n string) {
			kit.CountedTabs(tk, d.pluginsTab, locales.PluginsTitle(), []kit.TabItem{
				{Text: locales.PluginsTabsMarket()},
				{Text: locales.PluginsTabsInstalled(), Count: n},
			})
		})
		kit.Button(tk, locales.PluginsInstallDialogOpen, kit.ButtonOpts{Variant: kit.Secondary, Size: kit.SizeSM, Icon: "package-plus"}).
			OnClick(install.show)
	})
}

func typeName(t string, categories []api.CatalogTag) string {
	if name := model.CategoryName(categories, t, i18n.Locale()); name != "" {
		return name
	}
	switch t {
	case model.PluginChannel:
		return locales.PluginsTypesChannel()
	case model.PluginEngine:
		return locales.PluginsTypesEngine()
	case model.PluginAvatar:
		return locales.PluginsTypesAvatar()
	}
	return t
}

func (d *Page) showPlugins(tab int) {
	d.choose(SectionPlugins)
	d.pluginsTab.Set(tab)
}

func displayName(names api.LocalizedText, id string) string {
	if name := l10n.Localized(names, i18n.Locale()); name != "" {
		return name
	}
	return id
}

func opPending(op api.PluginOperation) bool {
	return model.OperationsPending([]api.PluginOperation{op})
}

func failure(err error) error {
	if errors.Is(err, context.Canceled) {
		return nil
	}
	return err
}

func (d *Page) toastError(err error) {
	if err = failure(err); err != nil {
		d.s.Toast(kit.Toast{Tone: kit.ToneDanger, Title: l10n.ErrorText(err)})
	}
}
