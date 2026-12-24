package fakeapi

import (
	"net/http"
	"slices"
	"strconv"
	"strings"

	"github.com/theopenbee/openbee/desktop/internal/api"
)

const (
	defaultTaskLimit = 50
	maxTaskLimit     = 200
)

func (s *Server) listWorkerTasks(q *request) reply {
	limit := defaultTaskLimit
	if raw := q.query("limit"); raw != "" {
		n, err := strconv.Atoi(raw)
		if err != nil || n <= 0 || n > maxTaskLimit {
			return codedReply(http.StatusBadRequest, "invalid_limit", "limit must be between 1 and "+strconv.Itoa(maxTaskLimit), nil)
		}
		limit = n
	}
	types, statuses := csv(q.query("type")), csv(q.query("status"))
	items := []api.WorkerTask{}
	for _, t := range s.st.WorkerTasks[q.param("id")] {
		if len(items) == limit {
			break
		}
		if matches(types, t.Type) && matches(statuses, t.Status) {
			if t.LastRun != nil {
				run := *t.LastRun
				t.LastRun = &run
			}
			items = append(items, t)
		}
	}
	return ok(map[string]any{"items": items})
}

func csv(raw string) []string {
	var out []string
	for _, v := range strings.Split(raw, ",") {
		if v = strings.TrimSpace(v); v != "" {
			out = append(out, v)
		}
	}
	return out
}

func matches(allowed []string, v string) bool {
	return len(allowed) == 0 || slices.Contains(allowed, v)
}
