package model

import (
	"slices"
	"strings"
	"unicode"

	"github.com/theopenbee/openbee/desktop/internal/api"
	"github.com/theopenbee/openbee/internal/uiblock"
)

const previewMaxCodePoints = 120

var mediaMarkers = []string{"\x00[file] ", "[file] "}

type EventEffect struct {
	Summaries            []api.ConversationSummary
	SummariesChanged     bool
	RefetchConversations bool
	RefetchWorkers       bool
	WorkerStatus         map[string]string
}

func hasMediaMarker(s string) bool {
	return slices.ContainsFunc(mediaMarkers, func(marker string) bool {
		return strings.HasPrefix(s, marker)
	})
}

func stripMediaMarkers(content string) string {
	rest := content
	for hasMediaMarker(rest) {
		end := strings.IndexByte(rest, '\n')
		if end == -1 {
			break
		}
		rest = rest[end+1:]
	}
	return rest
}

func PreviewText(content string) string {
	text := strings.Join(strings.FieldsFunc(uiblock.Preview(stripMediaMarkers(content), BlockLabels()), unicode.IsSpace), " ")
	runes := []rune(text)
	if len(runes) > previewMaxCodePoints {
		runes = runes[:previewMaxCodePoints]
	}
	return string(runes)
}

func SeqGap(last *uint64, seq uint64) bool {
	return last != nil && seq != *last+1
}

func workerIDsOf(ev api.ChatEvent) []string {
	chatWorker, _ := api.ConversationWorkerID(ev.ConversationID)
	var ids []string
	switch ev.Type {
	case "worker_status":
		ids = []string{ev.WorkerID}
	case "task":
		ids = []string{ev.WorkerID, chatWorker}
	case "message":
		handoff := ""
		if ev.Message != nil && ev.Message.Handoff != nil {
			handoff = ev.Message.Handoff.WorkerID
		}
		ids = []string{handoff, chatWorker}
	}
	out := make([]string, 0, len(ids))
	for _, id := range ids {
		if id != "" && !slices.Contains(out, id) {
			out = append(out, id)
		}
	}
	return out
}

func hasUnknownWorker(ev api.ChatEvent, workers map[string]api.Worker) bool {
	return slices.ContainsFunc(workerIDsOf(ev), func(id string) bool {
		_, ok := workers[id]
		return !ok
	})
}

const (
	ActivityIdle   = "idle"
	ActivityQueued = "queued"
	PhaseThinking  = "thinking"
	PhaseWorking   = "working"
)

func WorkerAvatarStatus(worker string, act api.ConversationActivity) string {
	switch act.State {
	case ActivityQueued:
		return ActivityQueued
	case ExecutionRunning:
		if act.Phase == PhaseThinking {
			return PhaseThinking
		}
		return PhaseWorking
	}
	return worker
}

func BeeAvatarStatus(act api.ConversationActivity, busy bool) string {
	switch {
	case act.State == ExecutionRunning && act.Phase == PhaseWorking:
		return PhaseWorking
	case busy || act.State == ExecutionRunning || act.State == ActivityQueued:
		return PhaseThinking
	}
	return ActivityIdle
}

func PhaseOnly(ev api.ChatEvent, summaries []api.ConversationSummary) bool {
	if ev.Type != "task" || ev.State != ExecutionRunning || ev.ExecutionID == "" {
		return false
	}
	i := slices.IndexFunc(summaries, func(c api.ConversationSummary) bool { return c.ID == ev.ConversationID })
	if i < 0 {
		return false
	}
	a := summaries[i].Activity
	return a.State == ExecutionRunning && a.ExecutionID == ev.ExecutionID
}

func activityOf(ev api.ChatEvent) api.ConversationActivity {
	if ev.State != ActivityQueued && ev.State != ExecutionRunning {
		return api.ConversationActivity{State: ActivityIdle}
	}
	return api.ConversationActivity{State: ev.State, QueuedAhead: ev.QueuedAhead, ExecutionID: ev.ExecutionID, Phase: ev.Phase}
}

func withMessage(c api.ConversationSummary, m api.ChatMessage, seen bool) api.ConversationSummary {
	last := &api.LastMessage{
		Sender:     m.Sender,
		Kind:       m.Kind,
		Preview:    PreviewText(m.Content),
		MediaPaths: m.MediaPaths,
		TS:         m.TS,
	}
	if m.Handoff != nil {
		last.HandoffWorkerID = m.Handoff.WorkerID
	}
	c.LastMessage = last
	if !seen {
		c.Unread++
	}
	return c
}

func ApplyEvent(ev api.ChatEvent, summaries []api.ConversationSummary, workers map[string]api.Worker, active string, visible bool) EventEffect {
	eff := EventEffect{Summaries: summaries}
	eff.RefetchWorkers = workers != nil && hasUnknownWorker(ev, workers)
	switch ev.Type {
	case "message", "task":
		if summaries == nil || (ev.Type == "message" && ev.Message == nil) {
			return eff
		}
		index := slices.IndexFunc(summaries, func(c api.ConversationSummary) bool { return c.ID == ev.ConversationID })
		if index == -1 {
			eff.RefetchConversations = true
			return eff
		}
		updated := summaries[index]
		if ev.Type == "task" {
			updated.Activity = activityOf(ev)
		} else {
			if ev.Message.Kind == "reset" {
				return eff
			}
			seen := ev.Message.Sender.Type == "user" || (active != "" && active == ev.ConversationID && visible)
			updated = withMessage(updated, *ev.Message, seen)
		}
		eff.Summaries = slices.Clone(summaries)
		eff.Summaries[index] = updated
		eff.SummariesChanged = true
	case "worker_status":
		if w, ok := workers[ev.WorkerID]; ok && w.Status != ev.Status {
			eff.WorkerStatus = map[string]string{ev.WorkerID: ev.Status}
		}
	}
	return eff
}
