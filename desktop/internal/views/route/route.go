package route

import (
	"net/url"
	"strings"

	"github.com/theopenbee/openbee/desktop/internal/api"
)

const (
	PanelConstraints = "constraints"
	PanelPermissions = "permissions"
	PanelEnv         = "env"
	PanelNew         = "new"
	PanelRun         = "run"
	PanelBee         = "bee"
)

const (
	ModeWorker = "worker"
	ModeBee    = "bee"
	ModeNew    = "new"
	ModeRun    = "run"
)

const (
	ConnectPath  = "/connect"
	SetupPath    = "/setup"
	LoginPath    = "/login"
	WelcomePath  = "/welcome"
	ChatPath     = "/chat"
	SettingsPath = "/settings"
	PanelQuery   = "panel"
	RunQuery     = "run"
)

type Nav interface {
	Push(target string)
	Replace(target string)
	Path() string
	Query(name string) string
}

type Panel struct {
	Mode string
	Tab  string
	Run  string
}

func Chat(conversationParam string) string {
	if conversationParam == "" {
		return ChatPath
	}
	return ChatPath + "/" + url.PathEscape(conversationParam)
}

func ChatPanel(conversationParam, panel string) string {
	if panel == "" {
		return Chat(conversationParam)
	}
	return Chat(conversationParam) + "?" + url.Values{PanelQuery: {panel}}.Encode()
}

func ChatRun(conversationParam, executionID string) string {
	if executionID == "" {
		return Chat(conversationParam)
	}
	return Chat(conversationParam) + "?" + url.Values{PanelQuery: {PanelRun}, RunQuery: {executionID}}.Encode()
}

func Settings(section, plugin string) string {
	path := SettingsPath + "/" + url.PathEscape(section)
	if plugin == "" {
		return path
	}
	return path + "/" + url.PathEscape(plugin)
}

func IsSettings(path string) bool {
	return path == SettingsPath || strings.HasPrefix(path, SettingsPath+"/")
}

func IsChat(path string) bool {
	return path == ChatPath || strings.HasPrefix(path, ChatPath+"/")
}

func ConversationID(param string) string {
	switch {
	case param == "" || strings.Contains(param, ":"):
		return ""
	case param == api.BeeConversation:
		return api.BeeConversation
	}
	return api.WorkerConversation(param)
}

func Param(conversationID string) string {
	if conversationID == api.BeeConversation {
		return api.BeeConversation
	}
	id, _ := api.ConversationWorkerID(conversationID)
	return id
}

func ParsePanel(param, panel, run string) Panel {
	switch panel {
	case PanelNew:
		return Panel{Mode: ModeNew}
	case PanelRun:
		if param == "" || run == "" {
			return Panel{}
		}
		return Panel{Mode: ModeRun, Run: run}
	case PanelConstraints, PanelPermissions, PanelEnv:
		if param == "" || param == api.BeeConversation {
			return Panel{}
		}
		return Panel{Mode: ModeWorker, Tab: panel}
	case PanelBee:
		if param != api.BeeConversation {
			return Panel{}
		}
		return Panel{Mode: ModeBee}
	}
	return Panel{}
}

func ProfilePanel(conversationID string) (mode, panel string) {
	if conversationID == api.BeeConversation {
		return ModeBee, PanelBee
	}
	return ModeWorker, PanelConstraints
}

func IsProfile(p Panel) bool {
	return p.Mode == ModeWorker || p.Mode == ModeBee
}

func IsTabSwitch(from, to Panel) bool {
	return from.Mode == ModeWorker && to.Mode == ModeWorker
}
