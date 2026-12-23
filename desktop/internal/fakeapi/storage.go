package fakeapi

import (
	"net/http"
	"slices"

	"github.com/theopenbee/openbee/desktop/internal/api"
)

const (
	StorageHome    = "/home/admin/.openbee"
	maxRetainDays  = 3650
	storageKeyRest = "other"
)

var (
	storageKeys   = []string{"execution_logs", "chat_uploads", "channel_media", "workers", "plugins", "database"}
	cleanableKeys = []string{"execution_logs", "chat_uploads", "channel_media"}
)

type StorageFile struct {
	Key     string
	Bytes   int64
	AgeDays int
}

func (s *Server) storageRoutes() {
	s.route("GET /api/storage/usage", authUser, s.getStorageUsage)
	s.route("GET /api/storage/cleanup", authUser, s.getStorageCleanup)
	s.route("PUT /api/storage/cleanup", authUser, s.setStorageCleanup)
	s.route("POST /api/storage/cleanup/run", authUser, s.runStorageCleanup)
}

func (s *Server) getStorageUsage(*request) reply {
	sizes := map[string]int64{}
	for _, f := range s.st.StorageFiles {
		sizes[f.Key] += f.Bytes
	}
	usage := api.StorageUsage{Home: StorageHome, Items: []api.StorageItem{}}
	for _, key := range storageKeys {
		usage.Items = append(usage.Items, api.StorageItem{Key: key, Bytes: sizes[key], Cleanable: slices.Contains(cleanableKeys, key)})
		usage.TotalBytes += sizes[key]
	}
	slices.SortStableFunc(usage.Items, func(a, b api.StorageItem) int {
		switch {
		case a.Bytes > b.Bytes:
			return -1
		case a.Bytes < b.Bytes:
			return 1
		}
		return 0
	})
	usage.Items = append(usage.Items, api.StorageItem{Key: storageKeyRest, Bytes: sizes[storageKeyRest]})
	usage.TotalBytes += sizes[storageKeyRest]
	return ok(usage)
}

func (s *Server) getStorageCleanup(*request) reply {
	return ok(s.st.StorageCleanup)
}

func invalidRetention(days int) bool {
	return days < 1 || days > maxRetainDays
}

func retentionReply() reply {
	return codedReply(http.StatusBadRequest, "invalid_retention_days", "retention days out of range", nil)
}

func (s *Server) setStorageCleanup(q *request) reply {
	var req api.StorageCleanup
	if bad, good := q.decode(&req); !good {
		return bad
	}
	if invalidRetention(req.RetentionDays) {
		return retentionReply()
	}
	s.st.StorageCleanup = req
	return ok(req)
}

func (s *Server) runStorageCleanup(q *request) reply {
	var req struct {
		RetentionDays int `json:"retention_days"`
	}
	if bad, good := q.decode(&req); !good {
		return bad
	}
	if invalidRetention(req.RetentionDays) {
		return retentionReply()
	}
	var res api.StorageCleanupResult
	kept := s.st.StorageFiles[:0]
	for _, f := range s.st.StorageFiles {
		if slices.Contains(cleanableKeys, f.Key) && f.AgeDays > req.RetentionDays {
			res.Files++
			res.Bytes += f.Bytes
			continue
		}
		kept = append(kept, f)
	}
	s.st.StorageFiles = kept
	return ok(res)
}
