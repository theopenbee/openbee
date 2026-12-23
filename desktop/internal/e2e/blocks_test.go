package e2e

import (
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/theopenbee/openbee/desktop/internal/api"
	"github.com/theopenbee/openbee/desktop/internal/model"
	"github.com/theopenbee/openbee/desktop/internal/views/testkit"
	"github.com/theopenbee/openbee/desktop/locales"
	"github.com/theopenbee/openbee/internal/uiblock"
)

const (
	blocksH        = 1500
	blocksWait     = 4 * time.Minute
	chartTitle     = "Desktop live signups"
	checklistTitle = "Desktop live checklist"
	formTitle      = "Desktop live trip"
	firstItem      = "Write the notes"
	cityOption     = "Kyoto"
	submitLabel    = "Plan it"
	chartJSON      = `{"type":"chart","chart":"bar","title":"` + chartTitle + `","unit":"users","labels":["Mon","Tue","Wed"],"series":[{"name":"Signups","values":[120,180,150]}]}`
	checklistJSON  = `{"type":"checklist","title":"` + checklistTitle + `","items":["` + firstItem + `","Tag the release","Announce it"]}`
	formJSON       = `{"type":"form","title":"` + formTitle + `","fields":[{"name":"city","label":"City","input":"select","options":["` + cityOption + `","Osaka"],"required":true},{"name":"days","label":"Days","input":"number","min":1,"max":14,"value":3,"unit":"days"}],"submit":"` + submitLabel + `"}`
)

func liveFence(js string) string {
	return "```" + uiblock.Lang + "\n" + js + "\n```"
}

func blocksPrompt() string {
	content := strings.Join([]string{"Here is the launch plan.", liveFence(chartJSON), liveFence(checklistJSON), liveFence(formJSON)}, "\n\n")
	return "Call the send_message tool exactly once. Its content must be the text between the BEGIN and END lines below, copied verbatim. Send nothing else for this message.\n" +
		"Later, when I send you the trip details, reply with the single word PONG and nothing else.\n" +
		"BEGIN\n" + content + "\nEND"
}

func (a *admin) blockState(cid, mid string) map[string]uiblock.State {
	a.t.Helper()
	ctx, cancel := a.ctx()
	defer cancel()
	page, err := a.c.Messages(ctx, cid, 0, 0)
	a.must("list messages in "+cid, err)
	for _, m := range page.Messages {
		if m.ID == mid {
			return m.UIState
		}
	}
	a.t.Fatalf("admin: no message %s in %s", mid, cid)
	return nil
}

func (f *flow) checkBox(label string) (ui.AccessInfo, bool) {
	return f.T.AccessByRole(ui.RoleCheckBox, label)
}

func blocksBand() band {
	return band{x: paneX, y: blocksH / 2, top: chatTop, bottom: blocksH - chatBottom}
}

func TestLiveUIBlocks(t *testing.T) {
	cfg := loadConfig(t)
	name := uniqueName("blocks")
	ad := newAdmin(t, cfg)
	ad.sweep()
	w := ad.createWorker(name)
	cid := api.WorkerConversation(w.ID)
	ad.send(cid, blocksPrompt())

	f := &flow{Harness: testkit.Live(t, cfg.url, cfg.user, cfg.pass, windowW, blocksH), t: t, cfg: cfg, admin: ad}
	f.await("the new worker in the list", quickWait, func() bool { return f.shows(name) })
	f.click(name)

	var reply model.Message
	f.await("the worker's reply with openbee-ui blocks", blocksWait, func() bool {
		m, ok := f.message(cid, func(m model.Message) bool {
			return m.Sender.Type == senderWorker && strings.Contains(m.Content, "```"+uiblock.Lang)
		})
		reply = m
		return ok && f.shows(chartTitle) && f.shows(checklistTitle) && f.shows(formTitle)
	})
	blocks := 0
	for _, seg := range uiblock.Split(reply.Content) {
		if seg.Block {
			blocks++
		}
	}
	if blocks != 3 {
		t.Fatalf("worker reply has %d blocks, want 3: %q", blocks, reply.Content)
	}
	f.wantShown("Tue", locales.UiBlockProgress("0", "3"), "City", submitLabel)
	if box, ok := f.checkBox(firstItem); !ok || box.Checked {
		t.Fatalf("check box %q = %+v (found %v), want unchecked", firstItem, box, ok)
	}
	f.reveal(chartTitle, blocksBand())
	f.shot("blocks-chart")

	f.reveal(firstItem, blocksBand())
	f.click(firstItem)
	f.await("the tick saved on the server", quickWait, func() bool {
		for _, st := range f.admin.blockState(cid, reply.ID) {
			if len(st.Checked) == 3 && st.Checked[0] && !st.Checked[1] && !st.Checked[2] {
				return true
			}
		}
		return false
	})
	f.wantShown(locales.UiBlockProgress("1", "3"))

	f.reveal(submitLabel, blocksBand())
	f.click(submitLabel)
	f.wantShown(locales.UiBlockRequired())
	f.click(locales.ArcSelectPlaceholder())
	f.click(cityOption)
	f.shot("blocks-filled")
	f.click(submitLabel)

	var answer model.Message
	f.await("the submitted answers posted as the user's message", quickWait, func() bool {
		m, ok := f.message(cid, func(m model.Message) bool {
			return m.Sender.Type == senderUser && strings.Contains(m.Content, "- City: "+cityOption)
		})
		answer = m
		return ok && f.shows(locales.UiBlockSent())
	})
	if !strings.Contains(answer.Content, formTitle) || !strings.Contains(answer.Content, "- Days: 3 days") {
		t.Fatalf("posted answers = %q, want the form title, city and days", answer.Content)
	}
	submitted := false
	for _, st := range f.admin.blockState(cid, reply.ID) {
		if st.Values["city"] == cityOption && st.Values["days"] == "3" {
			submitted = true
		}
	}
	if !submitted {
		t.Fatalf("server ui_state = %+v, want the submitted city and days", f.admin.blockState(cid, reply.ID))
	}
	f.wantHidden(submitLabel)

	f.await("the worker's PONG after the answers", blocksWait, func() bool {
		_, ok := f.message(cid, func(m model.Message) bool {
			return m.Sender.Type == senderWorker && m.ID != reply.ID && containsFold(m.Content, pong) && m.TS >= answer.TS
		})
		return ok && f.summary(cid).Activity.State == stateIdle
	})
	f.shot("blocks-answered")

	g := &flow{Harness: testkit.Live(t, cfg.url, cfg.user, cfg.pass, windowW, blocksH), t: t, cfg: cfg, admin: ad}
	g.await("the worker in the list after signing in again", quickWait, func() bool { return g.shows(name) })
	g.click(name)
	g.await("the saved block state after signing in again", quickWait, func() bool {
		box, ok := g.checkBox(firstItem)
		return ok && box.Checked && g.shows(locales.UiBlockSent()) && g.shows(locales.UiBlockProgress("1", "3"))
	})
	g.wantHidden(submitLabel)
	g.reveal(formTitle, blocksBand())
	g.shot("blocks-reopened")
}
