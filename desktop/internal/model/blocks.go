package model

import (
	"github.com/theopenbee/openbee/desktop/locales"
	"github.com/theopenbee/openbee/internal/uiblock"
)

func BlockLabels() uiblock.Labels {
	return uiblock.Labels{
		Reply: locales.UiBlockReply(), Yes: locales.UiBlockYes(), No: locales.UiBlockNo(),
		Chart: locales.UiBlockChart(), Steps: locales.UiBlockSteps(), Cards: locales.UiBlockCards(),
		Swatches: locales.UiBlockSwatches(), Metrics: locales.UiBlockMetrics(),
		Checklist: locales.UiBlockChecklist(), Form: locales.UiBlockForm(),
	}
}

func BlockText(content string) string {
	return uiblock.Markdown(content, BlockLabels())
}
