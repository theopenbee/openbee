package store_test

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/http/httputil"
	"net/url"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/theopenbee/openbee/desktop/internal/api"
	"github.com/theopenbee/openbee/desktop/internal/fakeapi"
	"github.com/theopenbee/openbee/desktop/internal/prefs"
	"github.com/theopenbee/openbee/desktop/internal/store"
	"github.com/theopenbee/openbee/desktop/internal/store/storetest"
)

const mediaUploadPath = "/api/local/media"

func conversationPath(cid, action string) string {
	return "/api/local/conversations/" + cid + "/" + action
}

func withHistory(cid string, n int) func(st *fakeapi.State) {
	return func(st *fakeapi.State) {
		team(st)
		for i := range n {
			st.Messages[cid] = append(st.Messages[cid], api.ChatMessage{
				ID:      fmt.Sprintf("h%02d", i),
				Sender:  api.ChatSender{Type: "worker", ID: "w1"},
				Kind:    "message",
				Content: fmt.Sprintf("message %d", i),
				TS:      int64(1000 + i),
			})
		}
	}
}

func withActiveTask(seed func(st *fakeapi.State)) func(st *fakeapi.State) {
	return func(st *fakeapi.State) {
		seed(st)
		st.ActiveTasks["worker:w1"] = []api.ActiveTask{{ID: "t1", Instruction: "Build the site", Type: "immediate"}}
	}
}

func ensured(t *testing.T, st *store.Store, fix *storetest.Fixture, cid string) *store.Chat {
	t.Helper()
	ch := st.Chat(cid)
	ch.Ensure()
	fix.Settle(t)
	if !ch.Loaded || ch.Err != nil {
		t.Fatalf("chat %q Loaded=%v Err=%v, want loaded", cid, ch.Loaded, ch.Err)
	}
	return ch
}

func chatIDs(ch *store.Chat) []string {
	ids := make([]string, 0, len(ch.List.Msgs))
	for _, m := range ch.List.Msgs {
		ids = append(ids, m.ID)
	}
	return ids
}

func hasMessage(ch *store.Chat, id string) bool {
	return slices.Contains(chatIDs(ch), id)
}

func lastBody(t *testing.T, fake *fakeapi.Server, method, path string, out any) {
	t.Helper()
	calls := fake.Calls(method, path)
	if len(calls) == 0 {
		t.Fatalf("no %s %s call", method, path)
	}
	body := calls[len(calls)-1].Body
	if len(body) == 0 {
		body = []byte("{}")
	}
	if err := json.Unmarshal(body, out); err != nil {
		t.Fatalf("decode %s %s body %q: %v", method, path, body, err)
	}
}

func TestChatLoadsLatestPage(t *testing.T) {
	st, fake, fix := loaded(t, withHistory("worker:w1", 60))
	ch := st.Chat("worker:w1")
	if st.Chat("worker:w1") != ch {
		t.Fatal("Chat created a new object for the same conversation")
	}

	ch.Ensure()
	if !ch.Loading {
		t.Fatal("Loading false right after Ensure")
	}
	fix.Settle(t)

	ids := chatIDs(ch)
	if !ch.Loaded || ch.Loading || ch.Err != nil || !ch.List.HasMore {
		t.Fatalf("Loaded=%v Loading=%v Err=%v HasMore=%v, want the latest page with more", ch.Loaded, ch.Loading, ch.Err, ch.List.HasMore)
	}
	if len(ids) != 50 || ids[0] != "h10" || ids[49] != "h59" {
		t.Fatalf("messages = %d (%v … %v), want h10..h59", len(ids), ids[0], ids[len(ids)-1])
	}
	calls := fake.Calls("GET", conversationPath("worker:w1", "messages"))
	if len(calls) != 1 || calls[0].Query != "limit=50" {
		t.Fatalf("message calls = %+v, want one with limit=50", calls)
	}

	ch.Ensure()
	fix.Settle(t)
	if n := countCalls(fake, "GET", conversationPath("worker:w1", "messages")); n != 1 {
		t.Fatalf("message calls after a second Ensure = %d, want 1", n)
	}

	st.Logout()
	fix.Settle(t)
	if st.Chat("worker:w1") != ch || ch.Loaded || len(ch.List.Msgs) != 0 {
		t.Fatalf("after sign-out same=%v Loaded=%v messages=%d, want the cached chat reset", st.Chat("worker:w1") == ch, ch.Loaded, len(ch.List.Msgs))
	}
}

func TestChatLoadOlderPrepends(t *testing.T) {
	st, fake, fix := loaded(t, withHistory("worker:w1", 60))
	ch := ensured(t, st, fix, "worker:w1")
	path := conversationPath("worker:w1", "messages")

	fake.FailNext("GET", path, http.StatusInternalServerError, map[string]any{"error": "boom"})
	ch.LoadOlder()
	fix.Settle(t)
	if ch.OlderErr == nil || ch.LoadingOlder || len(ch.List.Msgs) != 50 || !ch.List.HasMore {
		t.Fatalf("after a failed older load OlderErr=%v LoadingOlder=%v messages=%d HasMore=%v", ch.OlderErr, ch.LoadingOlder, len(ch.List.Msgs), ch.List.HasMore)
	}

	ch.LoadOlder()
	if !ch.LoadingOlder || ch.OlderErr != nil {
		t.Fatalf("LoadingOlder=%v OlderErr=%v right after LoadOlder", ch.LoadingOlder, ch.OlderErr)
	}
	ch.LoadOlder()
	fix.Settle(t)

	calls := fake.Calls("GET", path)
	if len(calls) != 3 || calls[2].Query != "before=1010&limit=50" {
		t.Fatalf("message calls = %+v, want a third with before=1010&limit=50", calls)
	}
	ids := chatIDs(ch)
	if len(ids) != 60 || ids[0] != "h00" || ids[10] != "h10" || ids[59] != "h59" {
		t.Fatalf("messages = %d (%v … %v), want h00..h59", len(ids), ids[0], ids[len(ids)-1])
	}
	if ch.List.HasMore || ch.LoadingOlder || ch.OlderErr != nil {
		t.Fatalf("HasMore=%v LoadingOlder=%v OlderErr=%v after the last page", ch.List.HasMore, ch.LoadingOlder, ch.OlderErr)
	}

	ch.Refresh()
	fix.Settle(t)
	if ids := chatIDs(ch); len(ids) != 60 || ids[0] != "h00" || ch.List.HasMore {
		t.Fatalf("after a refresh messages=%d HasMore=%v, want the older history kept", len(ids), ch.List.HasMore)
	}
}

type olderGate struct {
	held    chan struct{}
	release chan struct{}
}

func gatedOlder(t *testing.T, seed func(st *fakeapi.State)) (*store.Store, *fakeapi.Server, *storetest.Fixture, *olderGate) {
	t.Helper()
	st, fake, fix := storetest.New(t, seed)
	target, err := url.Parse(fake.URL)
	if err != nil {
		t.Fatalf("parse fake url: %v", err)
	}
	gate := &olderGate{held: make(chan struct{}, 1), release: make(chan struct{})}
	forward := httputil.NewSingleHostReverseProxy(target)
	proxy := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Has("before") {
			gate.held <- struct{}{}
			select {
			case <-gate.release:
			case <-r.Context().Done():
				return
			}
		}
		forward.ServeHTTP(w, r)
	}))
	t.Cleanup(func() {
		proxy.CloseClientConnections()
		proxy.Close()
	})
	if err := fix.Prefs.Save(prefs.Prefs{Language: "en", ServerURL: proxy.URL}); err != nil {
		t.Fatalf("save prefs: %v", err)
	}
	st.Start()
	fix.Settle(t)
	if err := call(t, fix, func(done func(error)) { st.Login("admin", "secret", done) }); err != nil {
		t.Fatalf("Login: %v", err)
	}
	st.Workers.Ensure()
	st.Conversations.Ensure()
	fix.Settle(t)
	if !st.Workers.Loaded || !st.Conversations.Loaded || !st.Online {
		t.Fatalf("Workers.Loaded=%v Conversations.Loaded=%v Online=%v, want a loaded online store", st.Workers.Loaded, st.Conversations.Loaded, st.Online)
	}
	return st, fake, fix, gate
}

func awaitBusy(t *testing.T, st *store.Store, want int) {
	t.Helper()
	deadline := time.Now().Add(3 * time.Second)
	for st.Busy() != want {
		if time.Now().After(deadline) {
			t.Fatalf("Busy = %d, want %d", st.Busy(), want)
		}
		time.Sleep(time.Millisecond)
	}
}

func TestStaleOlderPageDroppedAfterRefresh(t *testing.T) {
	st, fake, fix, gate := gatedOlder(t, withHistory("worker:w1", 60))
	ch := ensured(t, st, fix, "worker:w1")
	path := conversationPath("worker:w1", "messages")

	ch.LoadOlder()
	select {
	case <-gate.held:
	case <-time.After(3 * time.Second):
		t.Fatal("older page request never reached the server")
	}
	fake.Update(func(st *fakeapi.State) {
		for i := range 60 {
			st.Messages["worker:w1"] = append(st.Messages["worker:w1"], api.ChatMessage{
				ID:      fmt.Sprintf("n%02d", i),
				Sender:  api.ChatSender{Type: "worker", ID: "w1"},
				Kind:    "message",
				Content: fmt.Sprintf("new %d", i),
				TS:      int64(5000 + i),
			})
		}
	})
	ch.Refresh()
	awaitBusy(t, st, 1)
	close(gate.release)
	awaitBusy(t, st, 0)
	fix.Settle(t)

	ids := chatIDs(ch)
	if len(ids) != 50 || ids[0] != "n10" || ids[49] != "n59" {
		t.Fatalf("messages = %d (%v … %v), want only the refreshed n10..n59 with no gap", len(ids), ids[0], ids[len(ids)-1])
	}
	if !ch.List.HasMore || ch.LoadingOlder || ch.OlderErr != nil {
		t.Fatalf("HasMore=%v LoadingOlder=%v OlderErr=%v, want more history and no load in flight", ch.List.HasMore, ch.LoadingOlder, ch.OlderErr)
	}
	calls := fake.Calls("GET", path)
	if len(calls) != 3 || calls[2].Query != "before=1010&limit=50" {
		t.Fatalf("message calls = %+v, want the held older request before=1010&limit=50 as the third", calls)
	}

	ch.LoadOlder()
	fix.Settle(t)
	ids = chatIDs(ch)
	var want []string
	for i := 20; i < 60; i++ {
		want = append(want, fmt.Sprintf("h%02d", i))
	}
	for i := range 60 {
		want = append(want, fmt.Sprintf("n%02d", i))
	}
	if !slices.Equal(ids, want) || !ch.List.HasMore {
		t.Fatalf("after loading older again messages = %v HasMore=%v, want h20..h59 then n00..n59 with more", ids, ch.List.HasMore)
	}
	if calls := fake.Calls("GET", path); len(calls) != 4 || calls[3].Query != "before=5010&limit=50" {
		t.Fatalf("message calls = %+v, want a fourth with before=5010&limit=50", calls)
	}
}

func TestSendOptimisticThenConfirmed(t *testing.T) {
	st, fake, fix := loaded(t, team)
	ch := ensured(t, st, fix, "worker:w1")
	fix.Clock.Advance(time.Hour)

	var got []error
	ch.Send("hello", nil, func(err error) { got = append(got, err) })
	if len(ch.List.Msgs) != 1 {
		t.Fatalf("messages right after Send = %d, want the optimistic one", len(ch.List.Msgs))
	}
	m := ch.List.Msgs[0]
	if !m.Pending || m.Content != "hello" || m.Sender.Type != "user" || m.Kind != "message" || len(m.ID) != 32 {
		t.Fatalf("optimistic message = %+v", m)
	}
	if want := fix.Clock.Now().UnixMilli(); m.TS != want {
		t.Fatalf("optimistic ts = %d, want %d", m.TS, want)
	}
	if ch.BeeBusy {
		t.Fatal("BeeBusy set by a worker conversation")
	}

	fix.Settle(t)
	if len(got) != 1 || got[0] != nil {
		t.Fatalf("done = %v, want one nil", got)
	}
	var req api.SendMessageRequest
	lastBody(t, fake, "POST", conversationPath("worker:w1", "messages"), &req)
	if req.ID != m.ID || req.Content != "hello" {
		t.Fatalf("send request = %+v, want id %q and content hello", req, m.ID)
	}
	stored := fake.Snapshot().Messages["worker:w1"]
	if len(stored) != 1 || stored[0].ID != m.ID || stored[0].TS == m.TS {
		t.Fatalf("stored = %+v, want the message with a server ts", stored)
	}
	if len(ch.List.Msgs) != 1 || ch.List.Msgs[0].TS != stored[0].TS {
		t.Fatalf("messages after confirm = %+v, want the server ts %d", ch.List.Msgs, stored[0].TS)
	}
	if n := countCalls(fake, "GET", "/api/local/conversations"); n != 1 {
		t.Fatalf("conversation list calls = %d, want no refetch after sending", n)
	}
	if got := lastMessageOf(st, "worker:w1"); got == nil || got.Preview != "hello" || got.Sender.Type != "user" || got.TS != stored[0].TS {
		t.Fatalf("last message = %+v, want the sent message at the server ts", got)
	}
}

func lastMessageOf(st *store.Store, cid string) *api.LastMessage {
	for _, c := range st.Conversations.Data {
		if c.ID == cid {
			return c.LastMessage
		}
	}
	return nil
}

func TestSendFailureRemovesAndReports(t *testing.T) {
	st, fake, fix := loaded(t, team)
	ch := ensured(t, st, fix, "bee")
	fake.FailNext("POST", conversationPath("bee", "messages"), http.StatusInternalServerError, map[string]any{"error": "boom"})

	var got error
	calls := 0
	ch.Send("hi", nil, func(err error) {
		got = err
		calls++
	})
	if len(ch.List.Msgs) != 1 || !ch.BeeBusy {
		t.Fatalf("messages=%d BeeBusy=%v right after Send", len(ch.List.Msgs), ch.BeeBusy)
	}
	fix.Settle(t)

	var apiErr *api.Error
	if calls != 1 || !errors.As(got, &apiErr) || apiErr.Status != http.StatusInternalServerError {
		t.Fatalf("done called %d times with %v, want one 500", calls, got)
	}
	if len(ch.List.Msgs) != 0 || ch.BeeBusy {
		t.Fatalf("messages=%d BeeBusy=%v after the failure, want removed and idle", len(ch.List.Msgs), ch.BeeBusy)
	}
	if n := countCalls(fake, "GET", "/api/local/conversations"); n != 1 {
		t.Fatalf("conversation list calls = %d, want no refetch after a failed send", n)
	}
}

func TestSendAttachmentOnlySendsSpace(t *testing.T) {
	st, fake, fix := loaded(t, team)
	ch := ensured(t, st, fix, "worker:w1")
	media := []string{"upload-1_a.png"}

	if err := call(t, fix, func(done func(error)) { ch.Send("", media, done) }); err != nil {
		t.Fatalf("Send: %v", err)
	}
	var req api.SendMessageRequest
	lastBody(t, fake, "POST", conversationPath("worker:w1", "messages"), &req)
	if req.Content != " " || !slices.Equal(req.MediaPaths, media) {
		t.Fatalf("send request = %+v, want a single space with the attachment", req)
	}
	if len(ch.List.Msgs) != 1 || ch.List.Msgs[0].Content != "" || !slices.Equal(ch.List.Msgs[0].MediaPaths, media) {
		t.Fatalf("messages = %+v, want the attachment with the typed content", ch.List.Msgs)
	}
	if got := lastMessageOf(st, "worker:w1"); got == nil || got.Preview != "" || !slices.Equal(got.MediaPaths, media) {
		t.Fatalf("last message = %+v, want the attachment without text", got)
	}
}

func TestBeeBusyUntilReply(t *testing.T) {
	st, fake, fix := loaded(t, team)
	bee := ensured(t, st, fix, "bee")
	worker := ensured(t, st, fix, "worker:w1")

	if err := call(t, fix, func(done func(error)) { worker.Send("task", nil, done) }); err != nil {
		t.Fatalf("worker Send: %v", err)
	}
	if bee.BeeBusy || worker.BeeBusy {
		t.Fatalf("BeeBusy bee=%v worker=%v after a worker send", bee.BeeBusy, worker.BeeBusy)
	}

	if err := call(t, fix, func(done func(error)) { bee.Send("plan", nil, done) }); err != nil {
		t.Fatalf("bee Send: %v", err)
	}
	if !bee.BeeBusy {
		t.Fatal("BeeBusy false after sending to the Bee")
	}

	fake.Reply("bee", api.ChatMessage{ID: "u1", Sender: api.ChatSender{Type: "user"}, Content: "echo"})
	fake.Reply("bee", api.ChatMessage{ID: "r1", Sender: api.ChatSender{Type: "system"}, Kind: "reset"})
	fake.Reply("worker:w1", api.ChatMessage{ID: "wr1", Content: "worker reply"})
	fix.Await(t, func() bool { return hasMessage(bee, "r1") && hasMessage(worker, "wr1") })
	if !bee.BeeBusy {
		t.Fatal("BeeBusy cleared by a user message, a reset or another conversation")
	}

	fake.Reply("bee", api.ChatMessage{ID: "b1", Content: "on it"})
	fix.Await(t, func() bool { return hasMessage(bee, "b1") })
	if bee.BeeBusy {
		t.Fatal("BeeBusy still set after the Bee replied")
	}
}

func TestIncomingMessageDeduped(t *testing.T) {
	st, fake, fix := loaded(t, team)
	ch := ensured(t, st, fix, "worker:w1")
	st.SetActive("worker:w1")
	path := conversationPath("worker:w1", "messages")

	fake.Reply("worker:w1", api.ChatMessage{ID: "m1", Content: "hi"})
	fix.Await(t, func() bool { return hasMessage(ch, "m1") })
	stored := fake.Snapshot().Messages["worker:w1"][0]
	fake.Emit(api.ChatEvent{Type: "message", ConversationID: "worker:w1", Message: &stored})
	fake.Reply("worker:w1", api.ChatMessage{ID: "m2", Content: "next"})
	fix.Await(t, func() bool { return hasMessage(ch, "m2") })
	if ids := chatIDs(ch); !slices.Equal(ids, []string{"m1", "m2"}) {
		t.Fatalf("messages after a repeated event = %v, want [m1 m2]", ids)
	}
	if !ch.List.Msgs[0].Pending {
		t.Fatal("live message not marked pending")
	}

	dropStream(t, fake, fix, st)
	fix.Clock.Advance(2 * time.Second)
	fix.Await(t, func() bool {
		return st.Online && countCalls(fake, "GET", path) == 2 && !ch.List.Msgs[0].Pending
	})
	if ids := chatIDs(ch); !slices.Equal(ids, []string{"m1", "m2"}) {
		t.Fatalf("messages after the resync refresh = %v, want [m1 m2]", ids)
	}
	if ch.List.Msgs[1].Pending {
		t.Fatal("refreshed message still pending")
	}
}

func TestMarkReadOnIncomingWhenActive(t *testing.T) {
	st, fake, fix := loaded(t, team)
	ch := ensured(t, st, fix, "worker:w1")
	readPath := conversationPath("worker:w1", "read")
	reads := func() int { return countCalls(fake, "POST", readPath) }

	ch.MarkRead(0)
	fake.Reply("worker:w1", api.ChatMessage{ID: "m1", Content: "unseen"})
	fix.Await(t, func() bool { return hasMessage(ch, "m1") })
	if n := reads(); n != 0 {
		t.Fatalf("read calls while inactive = %d, want 0", n)
	}

	st.SetActive("worker:w1")
	ch.MarkRead(0)
	fix.Await(t, func() bool { return summaryOf(t, st, "worker:w1").Unread == 0 })
	var body struct {
		TS int64 `json:"ts"`
	}
	lastBody(t, fake, "POST", readPath, &body)
	if n := reads(); n != 1 || body.TS != 0 {
		t.Fatalf("read calls = %d with ts %d, want one without a ts", n, body.TS)
	}

	fake.Reply("worker:w1", api.ChatMessage{ID: "m2", Content: "seen"})
	fix.Await(t, func() bool { return reads() == 2 })
	lastBody(t, fake, "POST", readPath, &body)
	m2 := fake.Snapshot().Messages["worker:w1"][1]
	if body.TS != m2.TS {
		t.Fatalf("read ts = %d, want the message ts %d", body.TS, m2.TS)
	}

	fake.Reply("worker:w1", api.ChatMessage{ID: "u1", Sender: api.ChatSender{Type: "user"}, Content: "mine"})
	fake.Reply("worker:w1", api.ChatMessage{ID: "r1", Sender: api.ChatSender{Type: "system"}, Kind: "reset"})
	fix.Await(t, func() bool { return hasMessage(ch, "r1") })
	if n := reads(); n != 2 {
		t.Fatalf("read calls after a user message and a reset = %d, want 2", n)
	}

	st.SetForeground(false)
	fake.Reply("worker:w1", api.ChatMessage{ID: "m3", Content: "hidden"})
	fix.Await(t, func() bool { return hasMessage(ch, "m3") })
	if n := reads(); n != 2 {
		t.Fatalf("read calls in the background = %d, want 2", n)
	}
}

func TestMarkReadAfterResyncWhenActive(t *testing.T) {
	st, fake, fix := loaded(t, team)
	ch := ensured(t, st, fix, "worker:w1")
	readPath := conversationPath("worker:w1", "read")
	st.SetActive("worker:w1")
	fix.Settle(t)
	before := countCalls(fake, "POST", readPath)

	dropStream(t, fake, fix, st)
	fake.Reply("worker:w1", api.ChatMessage{ID: "m1", Content: "sent while offline"})
	fix.Clock.Advance(2 * time.Second)
	fix.Await(t, func() bool { return st.Online && hasMessage(ch, "m1") })
	fix.Settle(t)
	if n := countCalls(fake, "POST", readPath) - before; n != 1 {
		t.Fatalf("read calls after the resync = %d, want 1", n)
	}
	if got := summaryOf(t, st, "worker:w1").Unread; got != 0 {
		t.Fatalf("unread after the resync of the open chat = %d, want 0", got)
	}
}

func TestClearConflictReturnsActiveTasks(t *testing.T) {
	st, fake, fix := loaded(t, withActiveTask(withHistory("worker:w1", 3)))
	ch := ensured(t, st, fix, "worker:w1")

	var tasks []api.ActiveTask
	var got error
	calls := 0
	ch.Clear(false, func(active []api.ActiveTask, err error) {
		tasks, got = active, err
		calls++
	})
	if !ch.Clearing {
		t.Fatal("Clearing false right after Clear")
	}
	fix.Settle(t)

	var apiErr *api.Error
	if calls != 1 || !errors.As(got, &apiErr) || apiErr.Status != http.StatusConflict {
		t.Fatalf("done called %d times with %v, want one 409", calls, got)
	}
	want := []api.ActiveTask{{ID: "t1", Instruction: "Build the site", Type: "immediate"}}
	if !reflect.DeepEqual(tasks, want) {
		t.Fatalf("active tasks = %+v, want %+v", tasks, want)
	}
	if ch.Clearing {
		t.Fatal("Clearing still set")
	}
	if body := fake.Calls("POST", conversationPath("worker:w1", "clear"))[0].Body; len(body) != 0 {
		t.Fatalf("clear body = %q, want none", body)
	}
	if c, m := countCalls(fake, "GET", "/api/local/conversations"), countCalls(fake, "GET", conversationPath("worker:w1", "messages")); c != 1 || m != 1 {
		t.Fatalf("calls after a conflict conversations=%d messages=%d, want no refetch", c, m)
	}
}

func TestClearForce(t *testing.T) {
	st, fake, fix := loaded(t, withActiveTask(withHistory("worker:w1", 3)))
	ch := ensured(t, st, fix, "worker:w1")

	var tasks []api.ActiveTask
	var got error
	calls := 0
	ch.Clear(true, func(active []api.ActiveTask, err error) {
		tasks, got = active, err
		calls++
	})
	fix.Settle(t)
	if calls != 1 || got != nil || tasks != nil || ch.Clearing {
		t.Fatalf("done called %d times with %v / %v, Clearing=%v", calls, tasks, got, ch.Clearing)
	}
	var body struct {
		Force bool `json:"force"`
	}
	lastBody(t, fake, "POST", conversationPath("worker:w1", "clear"), &body)
	if !body.Force {
		t.Fatal("clear request without force")
	}
	if len(fake.Snapshot().ActiveTasks["worker:w1"]) != 0 {
		t.Fatal("active tasks not cancelled")
	}
	if c, m := countCalls(fake, "GET", "/api/local/conversations"), countCalls(fake, "GET", conversationPath("worker:w1", "messages")); c != 2 || m != 2 {
		t.Fatalf("calls after clearing conversations=%d messages=%d, want one refetch each", c, m)
	}

	fake.Reply("worker:w1", api.ChatMessage{ID: "after", Content: "fresh start"})
	fix.Await(t, func() bool { return hasMessage(ch, "after") })
	resets := 0
	for _, m := range ch.List.Msgs {
		if m.Kind == "reset" {
			resets++
		}
	}
	if ids := chatIDs(ch); resets != 1 || len(ids) != 5 || ch.List.Msgs[3].Kind != "reset" {
		t.Fatalf("messages after clearing = %v with %d resets, want history, one reset, then the reply", ids, resets)
	}
}

func TestStop(t *testing.T) {
	st, fake, fix := loaded(t, team)
	ch := st.Chat("worker:w1")

	var got error
	calls := 0
	ch.Stop(func(err error) {
		got = err
		calls++
	})
	if !ch.Stopping {
		t.Fatal("Stopping false right after Stop")
	}
	fix.Settle(t)
	if calls != 1 || got != nil || ch.Stopping {
		t.Fatalf("done called %d times with %v, Stopping=%v", calls, got, ch.Stopping)
	}
	if n := countCalls(fake, "POST", conversationPath("worker:w1", "stop")); n != 1 {
		t.Fatalf("stop calls = %d, want 1", n)
	}
	if n := countCalls(fake, "GET", "/api/local/conversations"); n != 2 {
		t.Fatalf("conversation list calls = %d, want a refetch after stopping", n)
	}

	bee := st.Chat("bee")
	var apiErr *api.Error
	if err := call(t, fix, bee.Stop); !errors.As(err, &apiErr) || apiErr.Status != http.StatusBadRequest {
		t.Fatalf("bee Stop = %v, want 400", err)
	}
	if bee.Stopping {
		t.Fatal("Stopping still set after a failure")
	}
	if n := countCalls(fake, "GET", "/api/local/conversations"); n != 2 {
		t.Fatalf("conversation list calls = %d, want no refetch after a failed stop", n)
	}
}

func TestUploadReportsFailures(t *testing.T) {
	st, fake, fix := loaded(t, team)
	dir := t.TempDir()
	contents := map[string]string{"a.txt": "alpha", "b.txt": "beta", "c.txt": "gamma"}
	var paths []string
	for _, name := range []string{"a.txt", "b.txt", "c.txt"} {
		p := filepath.Join(dir, name)
		if err := os.WriteFile(p, []byte(contents[name]), 0o600); err != nil {
			t.Fatal(err)
		}
		paths = append(paths, p)
	}
	fake.FailNext("POST", mediaUploadPath, http.StatusInternalServerError, map[string]any{"error": "disk full"})

	var uploaded []string
	failed, calls := -1, 0
	st.Upload(paths, func(ok []string, n int) {
		uploaded, failed = ok, n
		calls++
	})
	fix.Settle(t)

	if calls != 1 || failed != 1 || len(uploaded) != 2 {
		t.Fatalf("done called %d times with %v and %d failed, want two uploaded and one failed", calls, uploaded, failed)
	}
	media := fake.Snapshot().Media
	last := -1
	for _, p := range uploaded {
		_, name, _ := strings.Cut(p, "_")
		if string(media[p]) != contents[name] {
			t.Fatalf("server file %q = %q, want %q", p, media[p], contents[name])
		}
		i := slices.Index([]string{"a.txt", "b.txt", "c.txt"}, name)
		if i <= last {
			t.Fatalf("uploaded = %v, want the selection order", uploaded)
		}
		last = i
	}
	if n := countCalls(fake, "POST", mediaUploadPath); n != 3 {
		t.Fatalf("upload calls = %d, want 3", n)
	}

	calls = 0
	st.Upload([]string{filepath.Join(dir, "missing.txt")}, func(ok []string, n int) {
		uploaded, failed = ok, n
		calls++
	})
	fix.Settle(t)
	if calls != 1 || failed != 1 || len(uploaded) != 0 {
		t.Fatalf("missing file: done called %d times with %v and %d failed", calls, uploaded, failed)
	}
	if n := countCalls(fake, "POST", mediaUploadPath); n != 3 {
		t.Fatalf("upload calls = %d, want no request for a missing file", n)
	}
}

func TestUploadBytes(t *testing.T) {
	st, fake, fix := loaded(t, team)

	var path string
	var got error
	calls := 0
	st.UploadBytes("pasted-1.png", []byte("png bytes"), func(p string, err error) {
		path, got = p, err
		calls++
	})
	fix.Settle(t)
	if calls != 1 || got != nil || !strings.HasSuffix(path, "_pasted-1.png") {
		t.Fatalf("done called %d times with %q / %v", calls, path, got)
	}
	if data := fake.Snapshot().Media[path]; string(data) != "png bytes" {
		t.Fatalf("server file = %q, want the pasted bytes", data)
	}
}

func TestMediaFileCached(t *testing.T) {
	st, fake, fix := loaded(t, func(st *fakeapi.State) {
		team(st)
		st.Media["m1_a.png"] = []byte("image bytes")
	})
	type result struct {
		path string
		err  error
	}
	var got []result
	collect := func(p string, err error) { got = append(got, result{p, err}) }

	st.MediaFile("m1_a.png", collect)
	st.MediaFile("m1_a.png", collect)
	fix.Settle(t)
	if len(got) != 2 || got[0].err != nil || got[1] != got[0] {
		t.Fatalf("results = %+v, want two identical successes", got)
	}
	local := got[0].path
	if filepath.Base(local) != "m1_a.png" || filepath.Base(filepath.Dir(local)) != "media" {
		t.Fatalf("local path = %q, want <cache>/media/m1_a.png", local)
	}
	if data, err := os.ReadFile(local); err != nil || string(data) != "image bytes" {
		t.Fatalf("cached file = %q, %v", data, err)
	}
	if n := countCalls(fake, "GET", "/api/local/media/m1_a.png"); n != 1 {
		t.Fatalf("download calls = %d, want 1 for concurrent requests", n)
	}

	st.MediaFile("nested/m1_a.png", collect)
	fix.Settle(t)
	if len(got) != 3 || got[2] != got[0] {
		t.Fatalf("cache hit result = %+v, want %+v", got[len(got)-1], got[0])
	}
	if n := countCalls(fake, "GET", "/api/local/media/m1_a.png"); n != 1 {
		t.Fatalf("download calls = %d, want no request on a cache hit", n)
	}

	st.MediaFile("gone.png", collect)
	fix.Settle(t)
	var apiErr *api.Error
	if len(got) != 4 || got[3].path != "" || !errors.As(got[3].err, &apiErr) || apiErr.Status != http.StatusNotFound {
		t.Fatalf("missing media result = %+v, want a 404", got[len(got)-1])
	}
	if _, err := os.Stat(filepath.Join(filepath.Dir(local), "gone.png")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("missing media left a cache file: %v", err)
	}
	if entries, _ := os.ReadDir(filepath.Dir(local)); len(entries) != 1 {
		t.Fatalf("cache entries = %v, want only m1_a.png", entries)
	}
}

func TestSaveMediaToDownloads(t *testing.T) {
	st, fake, fix := loaded(t, func(st *fakeapi.State) {
		team(st)
		st.Media["m1_clip.mp4"] = []byte("video bytes")
	})
	type result struct {
		path string
		err  error
	}
	var got []result
	collect := func(p string, err error) { got = append(got, result{p, err}) }

	st.SaveMedia("uploads/m1_clip.mp4", collect)
	st.SaveMedia("m1_clip.mp4", collect)
	fix.Settle(t)
	want := filepath.Join(fix.DownloadDir, "m1_clip.mp4")
	if len(got) != 2 || got[0] != (result{want, nil}) || got[1] != got[0] {
		t.Fatalf("results = %+v, want two saves to %s", got, want)
	}
	if data, err := os.ReadFile(want); err != nil || string(data) != "video bytes" {
		t.Fatalf("saved file = %q, %v", data, err)
	}
	if n := countCalls(fake, "GET", "/api/local/media/m1_clip.mp4"); n != 1 {
		t.Fatalf("download calls = %d, want 1 for concurrent requests", n)
	}
	if entries, _ := os.ReadDir(fix.DownloadDir); len(entries) != 1 {
		t.Fatalf("downloads entries = %v, want only m1_clip.mp4", entries)
	}
	if _, err := os.Stat(filepath.Join(fix.CacheDir, "media")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("media cache stat = %v, want a save to leave the cache alone", err)
	}

	if err := os.WriteFile(want, []byte("edited by the user"), 0o644); err != nil {
		t.Fatal(err)
	}
	st.SaveMedia("m1_clip.mp4", collect)
	fix.Settle(t)
	if len(got) != 3 || got[2] != got[0] {
		t.Fatalf("second save = %+v, want %+v", got[len(got)-1], got[0])
	}
	if n := countCalls(fake, "GET", "/api/local/media/m1_clip.mp4"); n != 1 {
		t.Fatalf("download calls = %d, want the saved file reused", n)
	}
	if data, _ := os.ReadFile(want); string(data) != "edited by the user" {
		t.Fatalf("saved file = %q, want the user's copy kept", data)
	}

	st.SaveMedia("gone.mp4", collect)
	fix.Settle(t)
	var apiErr *api.Error
	if len(got) != 4 || got[3].path != "" || !errors.As(got[3].err, &apiErr) || apiErr.Status != http.StatusNotFound {
		t.Fatalf("missing media result = %+v, want a 404", got[len(got)-1])
	}
	if entries, _ := os.ReadDir(fix.DownloadDir); len(entries) != 1 {
		t.Fatalf("downloads entries = %v, want no leftovers from the failed save", entries)
	}
}

func TestDownloadName(t *testing.T) {
	const id = "26d63ea6-656b-433d-9553-6ffa5da48555"
	for name, want := range map[string]string{
		id + "_report.pdf":             "report.pdf",
		id + "_backup.tar.gz":          "backup.tar.gz",
		id + "_" + id + "_a.txt":       id + "_a.txt",
		id + "_":                       id + "_",
		"m1_clip.mp4":                  "m1_clip.mp4",
		"2026-12-21_report.pdf":        "2026-12-21_report.pdf",
		strings.ToUpper(id) + "_x.png": strings.ToUpper(id) + "_x.png",
	} {
		if got := store.DownloadName(name); got != want {
			t.Errorf("downloadName(%q) = %q, want %q", name, got, want)
		}
	}
}

func TestNumberedName(t *testing.T) {
	for name, want := range map[string]string{
		"report.pdf":    "report (2).pdf",
		"v1.2_notes.md": "v1.2_notes (2).md",
		"backup.tar.gz": "backup (2).tar.gz",
		"backup.TAR.gz": "backup (2).TAR.gz",
		"Makefile":      "Makefile (2)",
		".env":          ".env (2)",
	} {
		if got := store.NumberedName(name, 0); got != name {
			t.Errorf("numberedName(%q, 0) = %q, want it unchanged", name, got)
		}
		if got := store.NumberedName(name, 2); got != want {
			t.Errorf("numberedName(%q, 2) = %q, want %q", name, got, want)
		}
	}
}

const (
	storedReport      = "26d63ea6-656b-433d-9553-6ffa5da48555_report.pdf"
	otherStoredReport = "7f1c2b9e-0a4d-4e8f-9b3a-5c6d7e8f9a0b_report.pdf"
)

func saveMedia(t *testing.T, st *store.Store, fix *storetest.Fixture, names ...string) []string {
	t.Helper()
	saved := make([]string, len(names))
	for i, name := range names {
		st.SaveMedia(name, func(p string, err error) {
			if err != nil {
				t.Errorf("save %s: %v", name, err)
			}
			saved[i] = p
		})
	}
	fix.Settle(t)
	return saved
}

func requireFile(t *testing.T, path, want string) {
	t.Helper()
	if data, err := os.ReadFile(path); err != nil || string(data) != want {
		t.Fatalf("%s = %q, %v; want %q", filepath.Base(path), data, err, want)
	}
}

func TestSaveMediaDropsTheStoredID(t *testing.T) {
	st, fake, fix := loaded(t, func(st *fakeapi.State) {
		team(st)
		st.Media[storedReport] = []byte("first")
		st.Media[otherStoredReport] = []byte("second")
	})
	var cached []string
	st.MediaFile(storedReport, func(p string, err error) {
		if err != nil {
			t.Errorf("cache media: %v", err)
		}
		cached = append(cached, p)
	})
	report := filepath.Join(fix.DownloadDir, "report.pdf")
	if got := saveMedia(t, st, fix, "uploads/"+storedReport); got[0] != report {
		t.Fatalf("saved = %q, want %s", got, report)
	}
	requireFile(t, report, "first")
	if len(cached) != 1 || filepath.Base(cached[0]) != storedReport {
		t.Fatalf("cached = %q, want the stored name kept in the cache", cached)
	}

	numbered := filepath.Join(fix.DownloadDir, "report (1).pdf")
	if got := saveMedia(t, st, fix, otherStoredReport); got[0] != numbered {
		t.Fatalf("saved = %q, want %s for a second file with the same name", got, numbered)
	}
	requireFile(t, numbered, "second")
	requireFile(t, report, "first")

	if got := saveMedia(t, st, fix, storedReport, otherStoredReport); !slices.Equal(got, []string{report, numbered}) {
		t.Fatalf("saving again = %q, want %q", got, []string{report, numbered})
	}
	if n := countCalls(fake, "GET", "/api/local/media/"+storedReport); n != 2 {
		t.Fatalf("download calls = %d, want one save and one cache fetch", n)
	}
	if n := countCalls(fake, "GET", "/api/local/media/"+otherStoredReport); n != 1 {
		t.Fatalf("download calls = %d, want the saved file reused", n)
	}
	if entries, _ := os.ReadDir(fix.DownloadDir); len(entries) != 2 {
		t.Fatalf("downloads entries = %v, want report.pdf and report (1).pdf", entries)
	}
}

func TestSaveMediaKeepsTheUsersFiles(t *testing.T) {
	st, _, fix := loaded(t, func(st *fakeapi.State) {
		team(st)
		st.Media[storedReport] = []byte("from openbee")
	})
	if err := os.MkdirAll(fix.DownloadDir, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"report.pdf", "report (1).pdf"} {
		if err := os.WriteFile(filepath.Join(fix.DownloadDir, name), []byte("mine"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	want := filepath.Join(fix.DownloadDir, "report (2).pdf")
	if got := saveMedia(t, st, fix, storedReport); got[0] != want {
		t.Fatalf("saved = %q, want %s", got, want)
	}
	requireFile(t, want, "from openbee")
	requireFile(t, filepath.Join(fix.DownloadDir, "report.pdf"), "mine")
	requireFile(t, filepath.Join(fix.DownloadDir, "report (1).pdf"), "mine")
}

func TestSaveMediaNamesConcurrentDuplicatesApart(t *testing.T) {
	st, _, fix := loaded(t, func(st *fakeapi.State) {
		team(st)
		st.Media[storedReport] = []byte("first")
		st.Media[otherStoredReport] = []byte("second")
	})
	got := saveMedia(t, st, fix, storedReport, otherStoredReport)
	names := []string{filepath.Base(got[0]), filepath.Base(got[1])}
	if slices.Sort(names); !slices.Equal(names, []string{"report (1).pdf", "report.pdf"}) {
		t.Fatalf("saved = %q, want report.pdf and report (1).pdf", got)
	}
	requireFile(t, got[0], "first")
	requireFile(t, got[1], "second")
	if again := saveMedia(t, st, fix, storedReport, otherStoredReport); !slices.Equal(again, got) {
		t.Fatalf("saving again = %q, want %q", again, got)
	}
}

func TestSaveMediaRemembersSavedFilesAcrossRestarts(t *testing.T) {
	seed := func(st *fakeapi.State) {
		team(st)
		st.Media[storedReport] = []byte("%PDF-1.7")
	}
	st, _, fix := loaded(t, seed)
	report := filepath.Join(fix.DownloadDir, "report.pdf")
	if got := saveMedia(t, st, fix, storedReport); got[0] != report {
		t.Fatalf("saved = %q, want %s", got, report)
	}

	sameDirs := func(o *store.Options) { o.CacheDir, o.DownloadDir = fix.CacheDir, fix.DownloadDir }
	restarted, fake, refix := signedIn(t, seed, sameDirs)
	if got := saveMedia(t, restarted, refix, storedReport); got[0] != report {
		t.Fatalf("saved after a restart = %q, want %s", got, report)
	}
	if n := countCalls(fake, "GET", "/api/local/media/"+storedReport); n != 0 {
		t.Fatalf("download calls after a restart = %d, want the saved file reused", n)
	}

	if err := os.Remove(report); err != nil {
		t.Fatal(err)
	}
	if got := saveMedia(t, restarted, refix, storedReport); got[0] != report {
		t.Fatalf("saved after the user deleted the file = %q, want %s", got, report)
	}
	requireFile(t, report, "%PDF-1.7")
	if n := countCalls(fake, "GET", "/api/local/media/"+storedReport); n != 1 {
		t.Fatalf("download calls = %d, want a fresh copy after the user deleted it", n)
	}
}

func TestSaveMediaWithoutDownloadsDir(t *testing.T) {
	st, fake, fix := storetest.New(t, func(st *fakeapi.State) {
		team(st)
		st.Media["m1_clip.mp4"] = []byte("video bytes")
	}, func(o *store.Options) { o.DownloadDir = "" })
	var path string
	var err error
	calls := 0
	st.SaveMedia("m1_clip.mp4", func(p string, e error) { path, err, calls = p, e, calls+1 })
	fix.Settle(t)
	if calls != 1 || path != "" || err == nil {
		t.Fatalf("save without a downloads directory: %d calls, path %q, err %v; want one error", calls, path, err)
	}
	if n := countCalls(fake, "GET", "/api/local/media/m1_clip.mp4"); n != 0 {
		t.Fatalf("download calls = %d, want none", n)
	}
}

func TestReadMediaWithLimit(t *testing.T) {
	st, fake, fix := loaded(t, func(st *fakeapi.State) {
		team(st)
		st.Media["m1_notes.md"] = []byte("# notes")
	})
	type result struct {
		data string
		err  error
	}
	got := map[string]result{}
	read := func(key, path string, limit int64) {
		st.ReadMedia(path, limit, func(data []byte, err error) { got[key] = result{string(data), err} })
	}

	read("fits", "uploads/m1_notes.md", 7)
	read("over", "m1_notes.md", 6)
	read("missing", "gone.md", 7)
	fix.Settle(t)
	if got["fits"] != (result{"# notes", nil}) {
		t.Fatalf("read = %+v, want the file", got["fits"])
	}
	if !errors.Is(got["over"].err, api.ErrMediaTooLarge) {
		t.Fatalf("over the limit = %+v, want ErrMediaTooLarge", got["over"])
	}
	if !api.IsStatus(got["missing"].err, http.StatusNotFound) {
		t.Fatalf("missing = %+v, want a 404", got["missing"])
	}
	if n := countCalls(fake, "GET", "/api/local/media/m1_notes.md"); n != 2 {
		t.Fatalf("download calls = %d, want 2 uncached reads", n)
	}
	if entries, _ := os.ReadDir(fix.CacheDir); len(entries) != 0 {
		t.Fatalf("cache entries = %v, want reads to leave the cache alone", entries)
	}
}

func choicePath(cid, mid string) string {
	return conversationPath(cid, "messages/"+mid+"/choice")
}

func withQuestion(cid string) func(st *fakeapi.State) {
	return func(st *fakeapi.State) {
		team(st)
		sender := api.ChatSender{Type: "bee"}
		if id, ok := api.ConversationWorkerID(cid); ok {
			sender = api.ChatSender{Type: "worker", ID: id}
		}
		st.Messages[cid] = []api.ChatMessage{{
			ID: "q1", Sender: sender, Kind: "message", Content: "Ship it?", TS: 1000,
			Buttons: []api.ChatButton{{Label: "Ship"}, {Label: "Drop", Style: api.ButtonDanger}},
		}}
	}
}

func choiceOf(ch *store.Chat, id string) *int {
	for _, m := range ch.List.Msgs {
		if m.ID == id {
			return m.Choice
		}
	}
	return nil
}

func TestChooseAppliesTheChoice(t *testing.T) {
	st, fake, fix := loaded(t, withQuestion("bee"))
	ch := ensured(t, st, fix, "bee")

	var got []error
	ch.Choose("q1", 1, func(err error) { got = append(got, err) })
	ch.Choose("q1", 0, func(err error) { got = append(got, err) })
	if index, ok := ch.Choosing("q1"); !ok || index != 1 || !ch.BeeBusy {
		t.Fatalf("Choosing = %d, %v BeeBusy=%v right after Choose, want 1 in flight and busy", index, ok, ch.BeeBusy)
	}
	fix.Settle(t)

	if len(got) != 1 || got[0] != nil {
		t.Fatalf("done = %v, want one nil", got)
	}
	if n := countCalls(fake, "POST", choicePath("bee", "q1")); n != 1 {
		t.Fatalf("choice calls = %d, want the second click ignored", n)
	}
	var req struct {
		Index *int `json:"index"`
	}
	lastBody(t, fake, "POST", choicePath("bee", "q1"), &req)
	if req.Index == nil || *req.Index != 1 {
		t.Fatalf("choice request index = %v, want 1", req.Index)
	}
	if _, ok := ch.Choosing("q1"); ok {
		t.Fatal("still choosing after the reply")
	}
	if c := choiceOf(ch, "q1"); c == nil || *c != 1 {
		t.Fatalf("choice = %v, want 1", c)
	}
	fix.Await(t, func() bool { return len(ch.List.Msgs) == 2 })
	posted := ch.List.Msgs[1]
	if posted.Sender.Type != "user" || posted.Content != "Drop" || posted.ID == "q1" {
		t.Fatalf("posted message = %+v, want the button text from the user", posted)
	}
	if !ch.BeeBusy {
		t.Fatal("BeeBusy cleared before the Bee replied")
	}

	fake.Reply("bee", api.ChatMessage{ID: "b1", Content: "Dropped"})
	fix.Await(t, func() bool { return hasMessage(ch, "b1") })
	if ch.BeeBusy {
		t.Fatal("BeeBusy still set after the Bee replied")
	}
}

func TestChooseTakenRefreshes(t *testing.T) {
	st, fake, fix := loaded(t, withQuestion("worker:w1"))
	ch := ensured(t, st, fix, "worker:w1")
	fake.Update(func(s *fakeapi.State) {
		taken := 0
		s.Messages["worker:w1"][0].Choice = &taken
	})

	err := call(t, fix, func(done func(error)) { ch.Choose("q1", 1, done) })
	if !api.IsStatus(err, http.StatusConflict) {
		t.Fatalf("Choose = %v, want 409", err)
	}
	if _, ok := ch.Choosing("q1"); ok || ch.BeeBusy {
		t.Fatalf("Choosing=%v BeeBusy=%v after the conflict", ok, ch.BeeBusy)
	}
	if n := countCalls(fake, "GET", conversationPath("worker:w1", "messages")); n != 2 {
		t.Fatalf("message calls = %d, want a refresh after the conflict", n)
	}
	if c := choiceOf(ch, "q1"); c == nil || *c != 0 {
		t.Fatalf("choice after the refresh = %v, want the one taken elsewhere", c)
	}
	if len(ch.List.Msgs) != 1 {
		t.Fatalf("messages = %+v, want nothing posted", ch.List.Msgs)
	}
}

func TestChooseFailureLeavesButtonsOpen(t *testing.T) {
	st, fake, fix := loaded(t, withQuestion("bee"))
	ch := ensured(t, st, fix, "bee")
	fake.FailNext("POST", choicePath("bee", "q1"), http.StatusServiceUnavailable, map[string]any{"error": "message queue is full"})

	err := call(t, fix, func(done func(error)) { ch.Choose("q1", 0, done) })
	if !api.IsStatus(err, http.StatusServiceUnavailable) {
		t.Fatalf("Choose = %v, want 503", err)
	}
	if _, ok := ch.Choosing("q1"); ok || ch.BeeBusy || choiceOf(ch, "q1") != nil {
		t.Fatalf("Choosing=%v BeeBusy=%v choice=%v after the failure, want open buttons", ok, ch.BeeBusy, choiceOf(ch, "q1"))
	}
	if n := countCalls(fake, "GET", conversationPath("bee", "messages")); n != 1 {
		t.Fatalf("message calls = %d, want no refresh after a failure", n)
	}

	if err := call(t, fix, func(done func(error)) { ch.Choose("q1", 0, done) }); err != nil {
		t.Fatalf("retry Choose = %v", err)
	}
	if c := choiceOf(ch, "q1"); c == nil || *c != 0 {
		t.Fatalf("choice after the retry = %v, want 0", c)
	}
}
