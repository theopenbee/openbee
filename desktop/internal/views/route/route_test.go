package route_test

import (
	"testing"

	"github.com/theopenbee/openbee/desktop/internal/api"
	"github.com/theopenbee/openbee/desktop/internal/views/route"
)

func TestConversationID(t *testing.T) {
	cases := map[string]string{
		"bee":       "bee",
		"w1":        "worker:w1",
		"":          "",
		"worker:w1": "",
	}
	for param, want := range cases {
		if got := route.ConversationID(param); got != want {
			t.Errorf("ConversationID(%q) = %q, want %q", param, got, want)
		}
	}
}

func TestParam(t *testing.T) {
	cases := map[string]string{
		"bee":         "bee",
		"worker:w1":   "w1",
		"":            "",
		"worker:":     "",
		"worker:a:b":  "",
		"unknown:w1":  "",
		"worker:w-42": "w-42",
	}
	for cid, want := range cases {
		if got := route.Param(cid); got != want {
			t.Errorf("Param(%q) = %q, want %q", cid, got, want)
		}
	}
	for _, param := range []string{"bee", "w1", "w-42"} {
		if got := route.Param(route.ConversationID(param)); got != param {
			t.Errorf("Param(ConversationID(%q)) = %q", param, got)
		}
	}
}

func TestChatPaths(t *testing.T) {
	cases := []struct{ got, want string }{
		{route.Chat(""), "/chat"},
		{route.Chat("bee"), "/chat/bee"},
		{route.Chat("w1"), "/chat/w1"},
		{route.Chat("a b"), "/chat/a%20b"},
		{route.ChatPanel("w9", route.PanelConstraints), "/chat/w9?panel=constraints"},
		{route.ChatPanel("bee", route.PanelNew), "/chat/bee?panel=new"},
		{route.ChatPanel("bee", route.PanelBee), "/chat/bee?panel=bee"},
		{route.ChatPanel("", route.PanelNew), "/chat?panel=new"},
		{route.ChatPanel("w1", ""), "/chat/w1"},
		{route.ChatRun("w1", "e1"), "/chat/w1?panel=run&run=e1"},
		{route.ChatRun("bee", "a&b"), "/chat/bee?panel=run&run=a%26b"},
		{route.ChatRun("w1", ""), "/chat/w1"},
	}
	for _, c := range cases {
		if c.got != c.want {
			t.Errorf("path = %q, want %q", c.got, c.want)
		}
	}
}

func TestParsePanelRoundTrip(t *testing.T) {
	states := []route.Panel{
		{},
		{Mode: route.ModeWorker, Tab: route.PanelConstraints},
		{Mode: route.ModeWorker, Tab: route.PanelPermissions},
		{Mode: route.ModeWorker, Tab: route.PanelEnv},
		{Mode: route.ModeNew},
	}
	for _, state := range states {
		value := state.Tab
		if state.Mode == route.ModeNew {
			value = route.PanelNew
		}
		if got := route.ParsePanel("w1", value, ""); got != state {
			t.Errorf("ParsePanel(w1, %q) = %+v, want %+v", value, got, state)
		}
	}
}

func TestParsePanelUnknownIsClosed(t *testing.T) {
	for _, value := range []string{"", "tasks", "overview", "sessions"} {
		if got := route.ParsePanel("w1", value, ""); got != (route.Panel{}) {
			t.Errorf("ParsePanel(w1, %q) = %+v, want closed", value, got)
		}
	}
}

func TestParsePanelNewOnAnyChat(t *testing.T) {
	for _, param := range []string{"bee", "w1", ""} {
		if got := route.ParsePanel(param, route.PanelNew, ""); got != (route.Panel{Mode: route.ModeNew}) {
			t.Errorf("ParsePanel(%q, new) = %+v, want the new worker form", param, got)
		}
	}
}

func TestParsePanelWorkerTabsOnlyInWorkerChats(t *testing.T) {
	want := route.Panel{Mode: route.ModeWorker, Tab: route.PanelEnv}
	if got := route.ParsePanel("w1", route.PanelEnv, ""); got != want {
		t.Errorf("ParsePanel(w1, env) = %+v, want %+v", got, want)
	}
	for _, param := range []string{"bee", ""} {
		if got := route.ParsePanel(param, route.PanelConstraints, ""); got != (route.Panel{}) {
			t.Errorf("ParsePanel(%q, constraints) = %+v, want closed", param, got)
		}
	}
}

func TestParsePanelBeeOnlyInTheBeeChat(t *testing.T) {
	if got := route.ParsePanel("bee", route.PanelBee, ""); got != (route.Panel{Mode: route.ModeBee}) {
		t.Errorf("ParsePanel(bee, bee) = %+v, want the Bee panel", got)
	}
	for _, param := range []string{"w1", ""} {
		if got := route.ParsePanel(param, route.PanelBee, ""); got != (route.Panel{}) {
			t.Errorf("ParsePanel(%q, bee) = %+v, want closed", param, got)
		}
	}
}

func TestProfilePanel(t *testing.T) {
	for _, c := range []struct{ cid, mode, panel string }{
		{api.BeeConversation, route.ModeBee, route.PanelBee},
		{api.WorkerConversation("w1"), route.ModeWorker, route.PanelConstraints},
	} {
		if mode, panel := route.ProfilePanel(c.cid); mode != c.mode || panel != c.panel {
			t.Errorf("ProfilePanel(%q) = %q, %q, want %q, %q", c.cid, mode, panel, c.mode, c.panel)
		}
	}
	for _, c := range []struct {
		panel route.Panel
		want  bool
	}{
		{route.Panel{Mode: route.ModeBee}, true},
		{route.Panel{Mode: route.ModeWorker, Tab: route.PanelEnv}, true},
		{route.Panel{Mode: route.ModeNew}, false},
		{route.Panel{Mode: route.ModeRun, Run: "e1"}, false},
		{route.Panel{}, false},
	} {
		if got := route.IsProfile(c.panel); got != c.want {
			t.Errorf("IsProfile(%+v) = %v, want %v", c.panel, got, c.want)
		}
	}
}

func TestParsePanelRunInAnyConversation(t *testing.T) {
	for _, param := range []string{"bee", "w1"} {
		want := route.Panel{Mode: route.ModeRun, Run: "e1"}
		if got := route.ParsePanel(param, route.PanelRun, "e1"); got != want {
			t.Errorf("ParsePanel(%q, run, e1) = %+v, want %+v", param, got, want)
		}
	}
	for _, c := range []struct{ param, run string }{{"w1", ""}, {"", "e1"}} {
		if got := route.ParsePanel(c.param, route.PanelRun, c.run); got != (route.Panel{}) {
			t.Errorf("ParsePanel(%q, run, %q) = %+v, want closed", c.param, c.run, got)
		}
	}
	if got := route.ParsePanel("w1", route.PanelEnv, "e1"); got.Run != "" {
		t.Errorf("ParsePanel(w1, env, e1) = %+v, want no run", got)
	}
}

func TestIsTabSwitch(t *testing.T) {
	constraints := route.Panel{Mode: route.ModeWorker, Tab: route.PanelConstraints}
	env := route.Panel{Mode: route.ModeWorker, Tab: route.PanelEnv}
	created := route.Panel{Mode: route.ModeNew}
	cases := []struct {
		from, to route.Panel
		want     bool
	}{
		{constraints, env, true},
		{route.Panel{}, constraints, false},
		{constraints, route.Panel{}, false},
		{constraints, created, false},
		{created, constraints, false},
		{route.Panel{Mode: route.ModeRun, Run: "e1"}, constraints, false},
	}
	for _, c := range cases {
		if got := route.IsTabSwitch(c.from, c.to); got != c.want {
			t.Errorf("IsTabSwitch(%+v, %+v) = %v, want %v", c.from, c.to, got, c.want)
		}
	}
}

func TestSettingsPaths(t *testing.T) {
	cases := []struct{ got, want string }{
		{route.Settings("env", ""), "/settings/env"},
		{route.Settings("plugins", ""), "/settings/plugins"},
		{route.Settings("plugins", "lark"), "/settings/plugins/lark"},
		{route.Settings("plugins", "a b"), "/settings/plugins/a%20b"},
	}
	for _, c := range cases {
		if c.got != c.want {
			t.Errorf("path = %q, want %q", c.got, c.want)
		}
	}
}

func TestPathKinds(t *testing.T) {
	cases := []struct {
		path           string
		chat, settings bool
	}{
		{"/chat", true, false},
		{"/chat/w1", true, false},
		{"/chatter", false, false},
		{"/settings", false, true},
		{"/settings/env", false, true},
		{"/settings/plugins/lark", false, true},
		{"/settingsx", false, false},
		{"/login", false, false},
	}
	for _, c := range cases {
		if got := route.IsChat(c.path); got != c.chat {
			t.Errorf("IsChat(%q) = %v, want %v", c.path, got, c.chat)
		}
		if got := route.IsSettings(c.path); got != c.settings {
			t.Errorf("IsSettings(%q) = %v, want %v", c.path, got, c.settings)
		}
	}
}
