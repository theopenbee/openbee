package store

import (
	"context"
	"encoding/json"
	"errors"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"sync"

	"github.com/theopenbee/openbee/desktop/internal/api"
	"github.com/theopenbee/openbee/desktop/internal/prefs"
)

type savedFiles struct {
	mu     sync.Mutex
	path   string
	loaded bool
	files  map[string]string
}

func (f *savedFiles) save(ctx context.Context, c *api.Client, dir, name string) (string, error) {
	if local := f.find(dir, name); local != "" {
		return local, nil
	}
	tmp, err := downloadTemp(ctx, c, dir, name)
	if err != nil {
		return "", err
	}
	local, err := claimName(dir, downloadName(name))
	if err == nil {
		if err = os.Rename(tmp, local); err != nil {
			_ = os.Remove(local)
		}
	}
	if err != nil {
		_ = os.Remove(tmp)
		return "", wrap("save download", err)
	}
	f.record(name, local)
	return local, nil
}

func (f *savedFiles) find(dir, name string) string {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.load()
	local := f.files[name]
	if local == "" || filepath.Dir(local) != filepath.Clean(dir) || !isFile(local) {
		return ""
	}
	return local
}

func (f *savedFiles) record(name, local string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.load()
	f.files[name] = local
	if f.path == "" {
		return
	}
	data, err := json.Marshal(f.files)
	if err == nil {
		err = prefs.WriteFileAtomic(f.path, data)
	}
	if err != nil {
		log.Printf("store: record saved download %s: %v", name, err)
	}
}

func (f *savedFiles) load() {
	if f.loaded {
		return
	}
	f.loaded = true
	f.files = map[string]string{}
	if f.path == "" {
		return
	}
	data, err := os.ReadFile(f.path)
	if errors.Is(err, fs.ErrNotExist) {
		return
	}
	var files map[string]string
	if err == nil {
		err = json.Unmarshal(data, &files)
	}
	if err != nil {
		log.Printf("store: load saved downloads: %v", err)
		return
	}
	for name, local := range files {
		if isFile(local) {
			f.files[name] = local
		}
	}
}

func claimName(dir, name string) (string, error) {
	for n := 0; ; n++ {
		local := filepath.Join(dir, numberedName(name, n))
		file, err := os.OpenFile(local, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
		if err == nil {
			return local, file.Close()
		}
		if !errors.Is(err, fs.ErrExist) {
			return "", err
		}
	}
}
