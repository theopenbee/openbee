package model

import (
	"strings"
	"testing"

	"github.com/theopenbee/openbee/desktop/locales"
)

func uiFence(js string) string {
	return "```openbee-ui\n" + js + "\n```"
}

func TestPreviewTextNamesBlocks(t *testing.T) {
	tests := []struct {
		name    string
		content string
		want    string
	}{
		{"titled block", "Here is the report:\n" + uiFence(`{"type":"chart","chart":"bar","title":"Weekly signups","labels":["Mon"],"series":[{"values":[3]}]}`) + "\nThat is all.",
			"Here is the report: Weekly signups That is all."},
		{"untitled block", uiFence(`{"type":"checklist","items":["Ship it"]}`), locales.UiBlockChecklist()},
		{"invalid block stays code", uiFence(`{"type":"chart"}`), "```openbee-ui {\"type\":\"chart\"} ```"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := PreviewText(tc.content); got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestHandoffPreviewNamesBlocks(t *testing.T) {
	content := "Plan:\n" + uiFence(`{"type":"steps","title":"Set up the bot","steps":[{"title":"Create the app"}]}`) + "\nGo."
	if got, want := HandoffPreview(content), "Plan:\nSet up the bot\nGo."; got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestBlockTextIsMarkdown(t *testing.T) {
	got := BlockText("Done:\n" + uiFence(`{"type":"checklist","id":"b1","title":"Launch","items":["Notes",{"label":"Tag","checked":true}]}`))
	for _, want := range []string{"Done:", "**Launch**", "- [ ] Notes", "- [x] Tag"} {
		if !strings.Contains(got, want) {
			t.Fatalf("BlockText = %q, want it to hold %q", got, want)
		}
	}
	if strings.Contains(got, "openbee-ui") {
		t.Fatalf("BlockText = %q still holds the fence", got)
	}
}
