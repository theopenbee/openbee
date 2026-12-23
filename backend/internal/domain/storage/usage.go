package storage

import (
	"context"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"

	"golang.org/x/sync/errgroup"
)

const (
	KeyExecutionLogs = "execution_logs"
	KeyChatUploads   = "chat_uploads"
	KeyChannelMedia  = "channel_media"
	KeyDatabase      = "database"
	KeyWorkers       = "workers"
	KeyPlugins       = "plugins"
	KeyOther         = "other"

	scanDepth   = 2
	maxScanners = 8
)

type Item struct {
	Key       string `json:"key"`
	Bytes     int64  `json:"bytes"`
	Cleanable bool   `json:"cleanable"`
}

type Usage struct {
	Home       string `json:"home"`
	TotalBytes int64  `json:"total_bytes"`
	Items      []Item `json:"items"`
}

type category struct {
	key       string
	dir       string
	cleanable bool
}

func (s *Service) categories() []category {
	return []category{
		{key: KeyExecutionLogs, dir: s.paths.ExecutionLogs, cleanable: true},
		{key: KeyChatUploads, dir: s.paths.ChatUploads, cleanable: true},
		{key: KeyChannelMedia, dir: s.paths.ChannelMedia, cleanable: true},
		{key: KeyWorkers, dir: s.paths.Workers},
		{key: KeyPlugins, dir: s.paths.Plugins},
	}
}

func (s *Service) Usage(ctx context.Context) (Usage, error) {
	cats := s.categories()
	dbFiles := s.databaseFiles()
	classify := func(path string) string {
		if dbFiles[path] {
			return KeyDatabase
		}
		for _, c := range cats {
			if c.dir != "" && within(path, c.dir) {
				return c.key
			}
		}
		return KeyOther
	}

	total := newTally()
	if s.paths.Home != "" {
		roots, err := collectRoots(ctx, s.paths.Home, scanDepth, classify, total)
		if err != nil {
			return Usage{}, err
		}
		parts, err := scanRoots(ctx, roots, classify)
		if err != nil {
			return Usage{}, err
		}
		for _, part := range parts {
			total.merge(part)
		}
	}
	for path := range dbFiles {
		if total.seen[path] {
			continue
		}
		if info, err := os.Stat(path); err == nil && info.Mode().IsRegular() {
			total.sizes[KeyDatabase] += info.Size()
		}
	}

	usage := Usage{Home: s.paths.Home, Items: make([]Item, 0, len(cats)+2)}
	add := func(key string, cleanable bool) {
		usage.Items = append(usage.Items, Item{Key: key, Bytes: total.sizes[key], Cleanable: cleanable})
		usage.TotalBytes += total.sizes[key]
	}
	for _, c := range cats {
		add(c.key, c.cleanable)
	}
	add(KeyDatabase, false)
	sort.SliceStable(usage.Items, func(i, j int) bool { return usage.Items[i].Bytes > usage.Items[j].Bytes })
	add(KeyOther, false)
	return usage, nil
}

type tally struct {
	sizes map[string]int64
	seen  map[string]bool
}

func newTally() *tally {
	return &tally{sizes: map[string]int64{}, seen: map[string]bool{}}
}

func (t *tally) add(key, path string, size int64) {
	t.sizes[key] += size
	if key == KeyDatabase {
		t.seen[path] = true
	}
}

func (t *tally) merge(o *tally) {
	for k, v := range o.sizes {
		t.sizes[k] += v
	}
	for k := range o.seen {
		t.seen[k] = true
	}
}

func collectRoots(ctx context.Context, dir string, depth int, classify func(string) string, t *tally) ([]string, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, nil
	}
	var roots []string
	for _, e := range entries {
		path := filepath.Join(dir, e.Name())
		switch {
		case e.Type().IsRegular():
			if info, err := e.Info(); err == nil {
				t.add(classify(path), path, info.Size())
			}
		case e.IsDir() && depth > 1:
			sub, err := collectRoots(ctx, path, depth-1, classify, t)
			if err != nil {
				return nil, err
			}
			roots = append(roots, sub...)
		case e.IsDir():
			roots = append(roots, path)
		}
	}
	return roots, nil
}

func scanRoots(ctx context.Context, roots []string, classify func(string) string) ([]*tally, error) {
	parts := make([]*tally, len(roots))
	g, ctx := errgroup.WithContext(ctx)
	g.SetLimit(min(runtime.NumCPU(), maxScanners))
	for i, root := range roots {
		parts[i] = newTally()
		g.Go(func() error { return walkInto(ctx, root, classify, parts[i]) })
	}
	return parts, g.Wait()
}

func walkInto(ctx context.Context, root string, classify func(string) string, t *tally) error {
	return filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if ctxErr := ctx.Err(); ctxErr != nil {
			return ctxErr
		}
		if err != nil || !d.Type().IsRegular() {
			return nil
		}
		if info, err := d.Info(); err == nil {
			t.add(classify(path), path, info.Size())
		}
		return nil
	})
}

func (s *Service) databaseFiles() map[string]bool {
	if s.paths.Database == "" {
		return map[string]bool{}
	}
	db := filepath.Clean(s.paths.Database)
	return map[string]bool{db: true, db + "-wal": true, db + "-shm": true, db + "-journal": true}
}

func within(path, dir string) bool {
	dir = filepath.Clean(dir)
	return path == dir || strings.HasPrefix(path, dir+string(filepath.Separator))
}
