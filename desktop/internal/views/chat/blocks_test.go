package chat_test

import (
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/theopenbee/openbee/desktop/internal/api"
	"github.com/theopenbee/openbee/desktop/internal/fakeapi"
	"github.com/theopenbee/openbee/desktop/internal/model"
	"github.com/theopenbee/openbee/desktop/internal/views/chat"
	"github.com/theopenbee/openbee/desktop/locales"
	"github.com/theopenbee/openbee/internal/uiblock"
)

const (
	blocksH = 1300

	barJSON       = `{"type":"chart","chart":"bar","title":"Weekly signups","unit":"users","labels":["Mon","Tue","Wed","Thu","Fri","Sat","Sun"],"series":[{"name":"Signups","values":[120,180,150,210,240,90,70]}]}`
	lineJSON      = `{"type":"chart","chart":"line","title":"API latency","unit":"ms","labels":["W1","W2","W3","W4","W5","W6","W7","W8"],"series":[{"name":"p50","values":[120,112,118,98,92,90,86,84]},{"name":"p95","values":[340,322,310,282,260,251,240,236]}]}`
	pieJSON       = `{"type":"chart","chart":"pie","title":"Traffic sources","labels":["Search","Direct","Social","Email"],"series":[{"values":[46,28,16,10]}]}`
	metricsJSON   = `{"type":"metrics","title":"This week","metrics":[{"label":"Revenue","value":"$12.4k","change":"+8.2%","tone":"positive","note":"vs last week"},{"label":"Churn","value":"2.1%","change":"+0.3%","tone":"negative"},{"label":"Active users","value":1840,"change":"flat"}]}`
	stepsJSON     = `{"type":"steps","title":"Connect the Telegram bot","steps":[{"title":"Create the bot","body":"Message **@BotFather** and send /newbot."},{"title":"Copy the token","body":"Keep it secret: anyone with it controls the bot."},{"title":"Paste it in OpenBee","body":"Open **Settings → Channels** and paste the token."}]}`
	swatchesJSON  = `{"type":"swatches","title":"Brand palette","colors":[{"name":"Honey","hex":"#f48120","note":"Primary actions"},{"name":"Ink","hex":"#17130f","note":"Text"},{"name":"Comb","hex":"#ffd0a0"},{"name":"Paper","hex":"#fff"}]}`
	checklistJSON = `{"type":"checklist","title":"Launch checklist","items":["Write the notes",{"label":"Tag the release","checked":true},"Announce it"]}`
	formJSON      = `{"type":"form","title":"Trip details","fields":[{"name":"city","label":"City","input":"select","options":["Kyoto","Osaka"],"required":true},{"name":"days","label":"Days","input":"slider","min":1,"max":14,"step":1,"value":5,"unit":"days"},{"name":"budget","label":"Budget","input":"number","min":0,"unit":"USD"},{"name":"note","label":"Note","input":"text","placeholder":"Anything else?"},{"name":"hotel","label":"Book a hotel","input":"toggle","value":true}],"submit":"Plan it"}`
)

func uiFence(js string) string {
	return "```openbee-ui\n" + js + "\n```"
}

func cardsJSON(images string) string {
	image := func(name string) string {
		if images == "" {
			return ""
		}
		return `,"image":"` + images + "/" + name + `.png"`
	}
	return `{"type":"cards","title":"Where to stay","cards":[` +
		`{"title":"Kyoto","subtitle":"Temples and quiet gardens","body":"Best in **autumn**, when the maples turn.","tag":"Culture","url":"https://example.com/kyoto"` + image("kyoto") + `},` +
		`{"title":"Osaka","subtitle":"Street food and nightlife","body":"Base yourself near Namba.","tag":"Food"` + image("osaka") + `},` +
		`{"title":"Nara","subtitle":"A day trip away","tag":"Day trip"` + image("nara") + `}]}`
}

func normalized(t *testing.T, parts ...string) string {
	t.Helper()
	out, err := uiblock.Normalize(strings.Join(parts, "\n"))
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func blockPath(cid, mid, bid, action string) string {
	return messagesPath(cid) + "/" + mid + "/blocks/" + bid + "/" + action
}

func (f *fixture) chatMessage(cid, id string) api.ChatMessage {
	for _, m := range f.Store.Chat(cid).List.Msgs {
		if m.ID == id {
			return m.ChatMessage
		}
	}
	f.t.Fatalf("no message %s in %s", id, cid)
	return api.ChatMessage{}
}

func (f *fixture) checked(label string) bool {
	f.t.Helper()
	box, ok := f.T.AccessByRole(ui.RoleCheckBox, label)
	if !ok {
		f.t.Fatalf("no check box %q; texts %q", label, f.T.Texts())
	}
	return box.Checked
}

func (f *fixture) wantCodeBlock(want bool) {
	f.t.Helper()
	_, ok := f.T.AccessByRole(ui.RoleGroup, locales.ArcCodeBlockRegion(uiblock.Lang))
	if ok != want {
		f.t.Fatalf("openbee-ui code block shown = %v, want %v; texts %q", ok, want, f.T.Texts())
	}
}

func TestUIBlockChartsAndMetrics(t *testing.T) {
	at := time.Now().Add(-time.Hour)
	f := newFixture(t, wideW, blocksH, "w1", seedChat(team(), workerCID,
		message("m1", "worker", "w1", normalized(t, "Here is this week's report.", uiFence(metricsJSON), uiFence(barJSON)), at),
		message("m2", "worker", "w1", normalized(t, "Latency keeps falling:", uiFence(lineJSON)), at.Add(time.Minute))))
	f.wantCodeBlock(false)
	f.wantShown("This week", "Revenue", "$12.4k", "+8.2%", "1840", "Weekly signups", "Signups", "Mon", "Sun", "API latency", "p50", "p95", "W1 – W8", locales.UiBlockUnit("users"), locales.UiBlockUnit("ms"))
	f.Shot("chat-ui-blocks-charts")

	tue, ok := f.T.Find("Tue")
	if !ok {
		t.Fatalf("no Tue label; texts %q", f.T.Texts())
	}
	f.T.MoveTo(ui.Point{X: tue.X + tue.W/2, Y: tue.Y - 40})
	f.settleMotion()
	f.wantShown("Tue: 180 users")
	f.wantHidden("Signups")
}

func TestUIBlockPieChart(t *testing.T) {
	f := newFixture(t, wideW, wideH, "w1", workerSays(normalized(t, uiFence(pieJSON))))
	f.wantShown("Traffic sources", "Search", "Direct", "46%", "28%", "100", locales.UiBlockTotal())
	f.Shot("chat-ui-blocks-pie")
	before := f.count("28")
	if err := f.T.Hover("Direct"); err != nil {
		t.Fatal(err)
	}
	f.settleMotion()
	if n := f.count("28"); n != before+1 {
		t.Fatalf("%q shown %d times while hovering Direct, want %d", "28", n, before+1)
	}
	f.wantHidden(locales.UiBlockTotal())
}

func TestUIBlockStepsNavigate(t *testing.T) {
	f := newFixture(t, wideW, wideH, "w1", workerSays(normalized(t, "Follow these:", uiFence(stepsJSON))))
	f.wantShown(locales.UiBlockStepOf("1", "3"), "Create the bot", "Connect the Telegram bot")
	f.wantHidden("Copy the token")
	f.Shot("chat-ui-blocks-steps")

	f.click(locales.UiBlockNext())
	f.wantShown(locales.UiBlockStepOf("2", "3"), "Copy the token")
	f.wantHidden("Create the bot")
	f.click(locales.UiBlockNext())
	f.click(locales.UiBlockNext())
	f.wantShown(locales.UiBlockStepOf("3", "3"), "Paste it in OpenBee")
	f.click(locales.UiBlockBack())
	f.wantShown(locales.UiBlockStepOf("2", "3"))
}

func TestUIBlockCardsAndSwatches(t *testing.T) {
	f := newFixture(t, wideW, blocksH, "w1", seedChat(team(), workerCID,
		message("m1", "worker", "w1", normalized(t, "Three bases for the trip:", uiFence(cardsJSON(""))), time.Now().Add(-time.Hour)),
		message("m2", "worker", "w1", normalized(t, uiFence(swatchesJSON)), time.Now().Add(-time.Minute))))
	f.wantShown("Where to stay", "Kyoto", "Temples and quiet gardens", "Culture", "Brand palette", "Honey", "#F48120", "#FFF")
	f.wantCodeBlock(false)

	f.click(locales.UiBlockCopyColor("#F48120"))
	if got := f.T.Clipboard(); got != "#F48120" {
		t.Fatalf("clipboard = %q, want the hex", got)
	}
	f.wantShown(locales.UiBlockColorCopied("#F48120"))

	f.click(locales.UiBlockOpenLink())
	f.wantShown(locales.ChatLinkTitle(), "https://example.com/kyoto")
}

func TestUIBlockCardImages(t *testing.T) {
	picture := pngImage(t, 240, 140)
	var served atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "image/png")
		_, _ = w.Write(picture)
		served.Add(1)
	}))
	defer srv.Close()
	f := newFixture(t, wideW, blocksH, "w1", seedChat(team(), workerCID,
		message("m1", "worker", "w1", normalized(t, "Three bases for the trip:", uiFence(cardsJSON(srv.URL))), time.Now().Add(-time.Hour)),
		message("m2", "worker", "w1", normalized(t, uiFence(swatchesJSON)), time.Now().Add(-time.Minute))))
	f.Fix.Await(t, func() bool { return served.Load() >= 3 })
	for range 5 {
		time.Sleep(20 * time.Millisecond)
		f.settleMotion()
	}
	f.wantShown("Kyoto", "Nara")
	f.Shot("chat-ui-blocks-cards")
}

func checklistChat(t *testing.T) func(st *fakeapi.State) {
	return workerSays(normalized(t, "Before we ship:", uiFence(checklistJSON)))
}

func TestUIBlockChecklistSaves(t *testing.T) {
	f := newFixture(t, wideW, wideH, "w1", checklistChat(t))
	f.wantShown("Launch checklist", locales.UiBlockProgress("1", "3"))
	if f.checked("Write the notes") || !f.checked("Tag the release") {
		t.Fatal("check boxes do not start from the block")
	}
	f.Shot("chat-ui-blocks-checklist")

	f.click("Write the notes")
	f.Fix.Await(t, func() bool {
		st := f.chatMessage(workerCID, "w").UIState["b1"]
		return reflect.DeepEqual(st.Checked, []bool{true, true, false})
	})
	f.settleMotion()
	calls := f.Fake.Calls(http.MethodPost, blockPath(workerCID, "w", "b1", "check"))
	if len(calls) != 1 {
		t.Fatalf("check calls = %d, want 1", len(calls))
	}
	var body struct {
		Item    int  `json:"item"`
		Checked bool `json:"checked"`
	}
	if err := json.Unmarshal(calls[0].Body, &body); err != nil || body.Item != 0 || !body.Checked {
		t.Fatalf("check body = %s (%v), want item 0 checked", calls[0].Body, err)
	}
	f.wantShown(locales.UiBlockProgress("2", "3"))
	if !f.checked("Write the notes") {
		t.Fatal("Write the notes unchecked after saving")
	}

	f.click("Tag the release")
	f.Fix.Await(t, func() bool {
		return reflect.DeepEqual(f.chatMessage(workerCID, "w").UIState["b1"].Checked, []bool{true, false, false})
	})
	f.settleMotion()
	f.wantShown(locales.UiBlockProgress("1", "3"))
}

func TestUIBlockChecklistFailureReverts(t *testing.T) {
	f := newFixture(t, wideW, wideH, "w1", checklistChat(t))
	f.Fake.FailNext(http.MethodPost, blockPath(workerCID, "w", "b1", "check"), http.StatusInternalServerError, map[string]string{"error": "disk is full"})
	f.click("Announce it")
	f.wantShown(locales.UiBlockCheckFailed(), "disk is full", locales.UiBlockProgress("1", "3"))
	if f.checked("Announce it") {
		t.Fatal("Announce it stays checked after the save failed")
	}
}

func formChat(t *testing.T) func(st *fakeapi.State) {
	return workerSays(normalized(t, "A few details first:", uiFence(formJSON)))
}

func (f *fixture) fillTrip() {
	f.t.Helper()
	f.click(locales.ArcSelectPlaceholder())
	f.click("Kyoto")
	f.typeInto("Budget", "1200")
}

func (f *fixture) typeInto(label, text string) {
	f.t.Helper()
	field, ok := f.T.AccessByRole(ui.RoleTextField, label)
	if !ok {
		f.t.Fatalf("no %s field; texts %q", label, f.T.Texts())
	}
	f.T.ClickAt(field.Bounds.Center())
	f.T.Key(0, ui.KeyEnd)
	f.T.Type(text)
	f.settleMotion()
}

func TestUIBlockFormSubmits(t *testing.T) {
	f := newFixture(t, wideW, blocksH, "w1", formChat(t))
	f.wantShown("Trip details", "City", "Days", "5 days", "Budget", "Book a hotel", locales.UiBlockRequired(), "≥ 0 USD")
	f.Shot("chat-ui-blocks-form")
	path := blockPath(workerCID, "w", "b1", "submit")

	f.click("Plan it")
	if n := len(f.Fake.Calls(http.MethodPost, path)); n != 0 {
		t.Fatalf("submit calls = %d before the required city was chosen", n)
	}

	f.fillTrip()
	f.wantHidden(locales.UiBlockRequired())
	f.typeInto("Budget", "x")
	if budget, _ := f.T.AccessByRole(ui.RoleTextField, "Budget"); !budget.Invalid {
		t.Fatalf("budget %q is not marked invalid", budget.Value)
	}
	f.click("Plan it")
	if n := len(f.Fake.Calls(http.MethodPost, path)); n != 0 {
		t.Fatalf("submit calls = %d with a budget that is not a number", n)
	}
	f.typeInto("Budget", "")
	f.T.Key(0, ui.KeyBackspace)
	f.settleMotion()

	f.click("Plan it")
	f.history(workerCID).await(2)
	calls := f.Fake.Calls(http.MethodPost, path)
	if len(calls) != 1 {
		t.Fatalf("submit calls = %d, want 1", len(calls))
	}
	var body struct {
		Values map[string]string `json:"values"`
	}
	if err := json.Unmarshal(calls[0].Body, &body); err != nil {
		t.Fatal(err)
	}
	want := map[string]string{"city": "Kyoto", "days": "5", "budget": "1200", "note": "", "hotel": "true"}
	if !reflect.DeepEqual(body.Values, want) {
		t.Fatalf("submitted %v, want %v", body.Values, want)
	}
	posted := f.Store.Chat(workerCID).List.Msgs[1]
	if posted.Sender.Type != "user" || !strings.Contains(posted.Content, "- City: Kyoto") || !strings.Contains(posted.Content, "- Budget: 1200 USD") {
		t.Fatalf("posted %+v, want the user's answers", posted)
	}
	f.wantShown(locales.UiBlockSent(), "1200 USD", locales.UiBlockYes())
	f.wantHidden("Plan it")
	f.Shot("chat-ui-blocks-form-sent")
}

func TestUIBlockFormAlreadySubmitted(t *testing.T) {
	f := newFixture(t, wideW, blocksH, "w1", formChat(t))
	f.Fake.Update(func(st *fakeapi.State) {
		st.Messages[workerCID][0].UIState = map[string]uiblock.State{"b1": {Values: map[string]string{"city": "Osaka", "days": "3", "hotel": "false"}}}
	})
	f.fillTrip()
	f.click("Plan it")
	f.wantShown(locales.UiBlockAlreadySubmitted())
	f.Fix.Await(t, func() bool { return len(f.chatMessage(workerCID, "w").UIState["b1"].Values) > 0 })
	f.settleMotion()
	f.wantShown(locales.UiBlockSent(), "Osaka", "3 days", locales.UiBlockNo())
	if n := f.history(workerCID).count(); n != 1 {
		t.Fatalf("%d messages, want nothing posted", n)
	}
}

func TestUIBlockFormFailureKeepsDraft(t *testing.T) {
	f := newFixture(t, wideW, blocksH, "w1", formChat(t))
	f.Fake.FailNext(http.MethodPost, blockPath(workerCID, "w", "b1", "submit"), http.StatusServiceUnavailable, map[string]string{"error": "message queue is full"})
	f.fillTrip()
	f.click("Plan it")
	f.wantShown(locales.UiBlockSubmitFailed(), "message queue is full", "Plan it", "Kyoto")
	f.click("Plan it")
	f.history(workerCID).await(2)
	f.wantShown(locales.UiBlockSent())
}

func TestUIBlockFromUserStaysCode(t *testing.T) {
	f := newFixture(t, wideW, wideH, "w1", seedChat(team(), workerCID,
		message("u1", "user", "", "Render this:\n"+uiFence(checklistJSON), time.Now().Add(-time.Hour))))
	f.wantCodeBlock(true)
	if _, ok := f.T.AccessByRole(ui.RoleCheckBox, "Write the notes"); ok {
		t.Fatal("a block the user sent renders as a checklist")
	}
}

func TestUIBlockInvalidFallsBackToCode(t *testing.T) {
	f := newFixture(t, wideW, wideH, "w1", workerSays("Broken:\n"+uiFence(`{"type":"chart","title":"No data"}`)+"\nValid:\n"+uiFence(checklistJSON)))
	f.wantCodeBlock(true)
	f.wantShown("Broken:", "Valid:", "Launch checklist")
	f.wantHidden("No data")
	if _, ok := f.T.AccessByRole(ui.RoleCheckBox, "Write the notes"); !ok {
		t.Fatal("the valid block beside an invalid one does not render")
	}
}

func TestUIBlockCopyMessageIsMarkdown(t *testing.T) {
	content := normalized(t, "Before we ship:", uiFence(checklistJSON))
	f := newFixture(t, wideW, wideH, "w1", workerSays(content))
	f.click(locales.ChatCopyMessage())
	if got, want := f.T.Clipboard(), model.BlockText(content); got != want || strings.Contains(got, uiblock.Lang) {
		t.Fatalf("clipboard = %q, want %q", got, want)
	}
}

func TestCollapseKeepsBlocksWhole(t *testing.T) {
	lines := func(n int, label string) string {
		out := make([]string, n)
		for i := range out {
			out[i] = fmt.Sprintf("%s line %d", label, i)
		}
		return strings.Join(out, "\n")
	}
	block := uiFence(checklistJSON)
	tests := []struct {
		name    string
		content string
		want    []string
		cut     bool
	}{
		{"short message", "Intro\n\n" + block + "\n\nOutro", []string{"Intro\n\n", "<checklist>", "\n\nOutro"}, false},
		{"block inside the budget stays whole", lines(40, "head") + "\n\n" + block + "\n\n" + lines(40, "tail"), []string{"", "<checklist>", ""}, true},
		{"block past the budget is left out", lines(70, "head") + "\n\n" + block, []string{""}, true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, cut := chat.CollapsedParts(tc.content)
			if cut != tc.cut || len(got) != len(tc.want) {
				t.Fatalf("got %d parts %q (cut %v), want %d (cut %v)", len(got), got, cut, len(tc.want), tc.cut)
			}
			for i, part := range got {
				if strings.Contains(part, uiblock.Lang) {
					t.Fatalf("part %d holds a split block: %q", i, part)
				}
				if tc.want[i] != "" && strings.TrimSpace(part) != strings.TrimSpace(tc.want[i]) {
					t.Fatalf("part %d = %q, want %q", i, part, tc.want[i])
				}
			}
		})
	}
}

func TestShowMoreWithBlocksKeepsPlace(t *testing.T) {
	steps := make([]string, 70)
	for i := range steps {
		steps[i] = fmt.Sprintf("- step %d of the release checklist", i)
	}
	long := normalized(t, strings.Join(steps[:40], "\n"), "", uiFence(metricsJSON), "", strings.Join(steps[40:], "\n"))
	msgs := append(replies(followHistory, time.Now().Add(-2*time.Hour)), message("long", "worker", "w1", long, time.Now().Add(-time.Minute)))
	f := newFixture(t, wideW, wideH, "w1", seedChat(team(), workerCID, msgs...))
	if !f.view.List(workerCID).AtEnd() {
		t.Fatal("the log does not open at its end")
	}
	anchor := "step 12 of the release checklist"
	before, ok := f.T.Find(anchor)
	if !ok {
		t.Fatalf("no %q before expanding; texts %q", anchor, f.T.Texts())
	}
	f.click(locales.CommonShowMore())
	after, ok := f.T.Find(anchor)
	if !ok || math.Abs(float64(after.Y-before.Y)) > 1 {
		t.Fatalf("%q moved from y=%v to y=%v (shown %v)", anchor, before.Y, after.Y, ok)
	}
	f.wantShown(locales.CommonShowLess(), "Revenue")
}

func TestUIBlockTallFormIsNotClipped(t *testing.T) {
	fields := make([]string, 10)
	for i := range fields {
		fields[i] = fmt.Sprintf(`{"name":"q%d","label":"Question %d","input":"text"}`, i, i+1)
	}
	form := `{"type":"form","title":"Survey","fields":[` + strings.Join(fields, ",") + `],"submit":"Save answers"}`
	f := newFixture(t, wideW, blocksH, "w1", workerSays(normalized(t, "Please fill this in:", uiFence(form))))
	f.wantHidden(locales.CommonShowMore())
	button, ok := f.T.AccessByRole(ui.RoleButton, "Save answers")
	if !ok || button.Bounds.H == 0 {
		t.Fatalf("submit button %+v (found %v), want it shown below a tall form", button.Bounds, ok)
	}
}

const (
	longBarJSON  = `{"type":"chart","chart":"bar","title":"Views by format","labels":["引用 + 100 字以上评论（13 条）","长推（26 条）","带视频（22 条）","英文（13 条）","纯文字（149 条）","引用 + 不到 30 字（22 条）"],"series":[{"values":[1.63,1.4,1.18,1.1,0.94,0.84]}]}`
	longLineJSON = `{"type":"chart","chart":"line","title":"Views by hour","labels":["06-09 点（15 条）","09-12 点（81 条）","12-14 点（23 条）","14-17 点（61 条）","17-19 点（13 条）","19-22 点（28 条）","22-02 点（12 条）"],"series":[{"values":[0.95,0.87,1.42,1.04,1.02,1,1.06]}]}`
)

func TestUIBlockChartLongLabels(t *testing.T) {
	at := time.Now().Add(-time.Hour)
	f := newFixture(t, narrowW, blocksH, "w1", seedChat(team(), workerCID,
		message("m1", "worker", "w1", normalized(t, uiFence(longBarJSON)), at),
		message("m2", "worker", "w1", normalized(t, uiFence(longLineJSON)), at.Add(time.Minute))))
	f.Shot("chat-ui-blocks-long-labels")
	f.Settle()
	f.T.Frame()
	for _, js := range []string{longBarJSON, longLineJSON} {
		var b uiblock.Block
		if err := json.Unmarshal([]byte(js), &b); err != nil {
			t.Fatal(err)
		}
		frame, ok := f.T.Find(b.Title)
		if !ok {
			t.Fatalf("no %q chart; texts %q", b.Title, f.T.Texts())
		}
		var prev ui.Rect
		for i, l := range b.Labels {
			r, ok := f.T.Find(l)
			if !ok {
				t.Fatalf("%s: label %q hidden; texts %q", b.Title, l, f.T.Texts())
			}
			if r.X < frame.X || r.X+r.W > frame.X+frame.W {
				t.Fatalf("%s: label %q at %+v spills out of the chart %+v", b.Title, l, r, frame)
			}
			if i > 0 && (r.X < prev.X+prev.W || r.Y != prev.Y) {
				t.Fatalf("%s: label %q at %+v overlaps or is out of line with %q at %+v", b.Title, l, r, b.Labels[i-1], prev)
			}
			prev = r
		}
	}
}
