package fakeapi

import (
	"fmt"
	"maps"
	"slices"
	"time"

	"github.com/theopenbee/openbee/desktop/internal/api"
)

type State struct {
	Initialized  bool
	Username     string
	Password     string
	Language     string
	Engines      []api.EngineInfo
	Models       map[string][]api.EngineModel
	Efforts      map[string][]string
	LegacyConfig bool
	Version      api.ServerVersion

	Workers       []api.Worker
	Conversations []api.ConversationSummary
	Messages      map[string][]api.ChatMessage
	ActiveTasks   map[string][]api.ActiveTask
	Executions    map[string]api.ExecutionDetail
	WorkerTasks   map[string][]api.WorkerTask

	Envs              []api.EnvConfig
	SystemConfigs     map[string]string
	OnboardingSkipped bool
	StorageFiles      []StorageFile
	StorageCleanup    api.StorageCleanup

	Plugins    []api.PluginDetail
	Catalog    api.PluginCatalog
	Operations []api.PluginOperation
	Avatars    map[string][]string

	Media       map[string][]byte
	RandomNames []string
}

func Engines(ids ...string) []api.EngineInfo {
	names := map[string]string{"claude": "Claude Code", "codex": "Codex", "pi": "Pi"}
	engines := make([]api.EngineInfo, len(ids))
	for i, id := range ids {
		name, known := names[id]
		if !known {
			name = id
		}
		engines[i] = api.EngineInfo{ID: id, Name: api.LocalizedText{"en": name, "zh": name}}
	}
	return engines
}

func seedState() State {
	st := State{
		Initialized:       true,
		Username:          "admin",
		Password:          "secret",
		Language:          "en",
		Engines:           Engines("claude", "codex", "pi"),
		Conversations:     []api.ConversationSummary{newSummary(api.BeeConversation)},
		Catalog:           api.PluginCatalog{SchemaVersion: 1},
		Version:           api.ServerVersion{Version: "1.0.6"},
		OnboardingSkipped: true,
		StorageCleanup:    api.StorageCleanup{RetentionDays: 90},
	}
	st.normalize()
	return st
}

func (st *State) normalize() {
	if st.Messages == nil {
		st.Messages = map[string][]api.ChatMessage{}
	}
	if st.ActiveTasks == nil {
		st.ActiveTasks = map[string][]api.ActiveTask{}
	}
	if st.Executions == nil {
		st.Executions = map[string]api.ExecutionDetail{}
	}
	if st.WorkerTasks == nil {
		st.WorkerTasks = map[string][]api.WorkerTask{}
	}
	if st.SystemConfigs == nil {
		st.SystemConfigs = map[string]string{}
	}
	if st.Media == nil {
		st.Media = map[string][]byte{}
	}
	if st.Models == nil {
		st.Models = map[string][]api.EngineModel{}
	}
	if st.Efforts == nil {
		st.Efforts = map[string][]string{}
	}
	if st.Avatars == nil {
		st.Avatars = map[string][]string{}
	}
}

func cloneState(st State) State {
	out := st
	out.Engines = slices.Clone(st.Engines)
	out.Models = make(map[string][]api.EngineModel, len(st.Models))
	for engine, models := range st.Models {
		out.Models[engine] = slices.Clone(models)
	}
	out.Efforts = make(map[string][]string, len(st.Efforts))
	for engine, levels := range st.Efforts {
		out.Efforts[engine] = slices.Clone(levels)
	}
	out.Workers = make([]api.Worker, len(st.Workers))
	for i, w := range st.Workers {
		w.EngineArgs = maps.Clone(w.EngineArgs)
		w.EngineModels = maps.Clone(w.EngineModels)
		w.EngineEfforts = maps.Clone(w.EngineEfforts)
		out.Workers[i] = w
	}
	out.Conversations = slices.Clone(st.Conversations)
	out.Messages = make(map[string][]api.ChatMessage, len(st.Messages))
	for cid, msgs := range st.Messages {
		out.Messages[cid] = slices.Clone(msgs)
	}
	out.ActiveTasks = make(map[string][]api.ActiveTask, len(st.ActiveTasks))
	for cid, tasks := range st.ActiveTasks {
		out.ActiveTasks[cid] = slices.Clone(tasks)
	}
	out.Executions = make(map[string]api.ExecutionDetail, len(st.Executions))
	for id, e := range st.Executions {
		out.Executions[id] = cloneExecution(e)
	}
	out.WorkerTasks = make(map[string][]api.WorkerTask, len(st.WorkerTasks))
	for id, tasks := range st.WorkerTasks {
		out.WorkerTasks[id] = slices.Clone(tasks)
	}
	out.Envs = slices.Clone(st.Envs)
	out.SystemConfigs = maps.Clone(st.SystemConfigs)
	out.Plugins = make([]api.PluginDetail, len(st.Plugins))
	for i, p := range st.Plugins {
		p.Config = maps.Clone(p.Config)
		p.Fields = slices.Clone(p.Fields)
		out.Plugins[i] = p
	}
	out.Catalog.Categories = slices.Clone(st.Catalog.Categories)
	out.Catalog.Tags = slices.Clone(st.Catalog.Tags)
	out.Catalog.Plugins = slices.Clone(st.Catalog.Plugins)
	out.Operations = slices.Clone(st.Operations)
	out.Avatars = make(map[string][]string, len(st.Avatars))
	for id, names := range st.Avatars {
		out.Avatars[id] = slices.Clone(names)
	}
	out.Media = maps.Clone(st.Media)
	out.RandomNames = slices.Clone(st.RandomNames)
	out.StorageFiles = slices.Clone(st.StorageFiles)
	return out
}

func (s *Server) Update(fn func(st *State)) {
	s.mu.Lock()
	defer s.mu.Unlock()
	fn(&s.st)
	s.st.normalize()
}

func (s *Server) Snapshot() State {
	s.mu.Lock()
	defer s.mu.Unlock()
	return cloneState(s.st)
}

func (s *Server) now() int64 {
	ts := time.Now().UnixMilli()
	if ts <= s.lastTS {
		ts = s.lastTS + 1
	}
	s.lastTS = ts
	return ts
}

func (s *Server) nextID(prefix string) string {
	s.idSeq++
	return fmt.Sprintf("%s-%d", prefix, s.idSeq)
}
