package store

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/theopenbee/openbee/desktop/internal/api"
)

const (
	uploadTimeout   = 10 * time.Minute
	downloadTimeout = 5 * time.Minute
	mediaCacheDir   = "media"
	savedIndexFile  = "downloads.json"
)

var (
	errNoCacheDir    = errors.New("media cache directory is not set")
	errNoDownloadDir = errors.New("downloads directory is not set")
)

var storedIDPrefix = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}_`)

type mediaFetch struct {
	waiters []func(localPath string, err error)
}

func (s *Store) initMedia() {
	s.media = map[string]*mediaFetch{}
	s.saved = &savedFiles{}
	if s.o.CacheDir != "" {
		s.saved.path = filepath.Join(s.o.CacheDir, savedIndexFile)
	}
	s.resets = append(s.resets, func() { s.media = map[string]*mediaFetch{} })
}

func (s *Store) Upload(paths []string, done func(ok []string, failed int)) {
	if done == nil {
		done = func([]string, int) {}
	}
	paths = slices.Clone(paths)
	s.async(func(ctx context.Context, c *api.Client) func() {
		results := make([]string, len(paths))
		var wg sync.WaitGroup
		for i, p := range paths {
			wg.Go(func() { results[i], _ = uploadFile(ctx, c, p) })
		}
		wg.Wait()
		var ok []string
		for _, r := range results {
			if r != "" {
				ok = append(ok, r)
			}
		}
		return func() { done(ok, len(paths)-len(ok)) }
	}, func() { done(nil, len(paths)) })
}

func (s *Store) UploadBytes(name string, data []byte, done func(path string, err error)) {
	if done == nil {
		done = func(string, error) {}
	}
	s.async(func(ctx context.Context, c *api.Client) func() {
		path, err := upload(ctx, c, name, bytes.NewReader(data))
		return func() { done(path, err) }
	}, func() { done("", context.Canceled) })
}

func (s *Store) MediaFile(mediaPath string, done func(localPath string, err error)) {
	dir := ""
	if s.o.CacheDir != "" {
		dir = filepath.Join(s.o.CacheDir, mediaCacheDir)
	}
	s.fetchMedia(mediaPath, dir, errNoCacheDir, nil, done)
}

func (s *Store) SaveMedia(mediaPath string, done func(localPath string, err error)) {
	s.fetchMedia(mediaPath, s.o.DownloadDir, errNoDownloadDir, s.saved, done)
}

func SplitStoredName(name string) (id, rest string, ok bool) {
	loc := storedIDPrefix.FindStringIndex(name)
	if loc == nil || loc[1] == len(name) {
		return "", name, false
	}
	return name[:loc[1]-1], name[loc[1]:], true
}

func downloadName(name string) string {
	_, rest, _ := SplitStoredName(name)
	return rest
}

func numberedName(name string, n int) string {
	if n == 0 {
		return name
	}
	ext := filepath.Ext(name)
	stem := strings.TrimSuffix(name, ext)
	if inner := filepath.Ext(stem); strings.EqualFold(inner, ".tar") {
		stem, ext = strings.TrimSuffix(stem, inner), inner+ext
	}
	if stem == "" {
		stem, ext = name, ""
	}
	return fmt.Sprintf("%s (%d)%s", stem, n, ext)
}

func (s *Store) ReadMedia(mediaPath string, limit int64, done func(data []byte, err error)) {
	s.async(func(ctx context.Context, c *api.Client) func() {
		ctx, cancel := context.WithTimeout(ctx, downloadTimeout)
		defer cancel()
		data, err := c.ReadMedia(ctx, mediaPath, limit)
		return func() { done(data, err) }
	}, func() { done(nil, context.Canceled) })
}

func (s *Store) fetchMedia(mediaPath, dir string, errNoDir error, saved *savedFiles, done func(localPath string, err error)) {
	if done == nil {
		done = func(string, error) {}
	}
	name, err := mediaName(mediaPath)
	if err == nil && dir == "" {
		err = errNoDir
	}
	if err != nil {
		s.o.Post(func() { done("", err) })
		return
	}
	key := filepath.Join(dir, name)
	if f, ok := s.media[key]; ok {
		f.waiters = append(f.waiters, done)
		return
	}
	f := &mediaFetch{waiters: []func(string, error){done}}
	s.media[key] = f
	finish := func(localPath string, err error) {
		if s.media[key] == f {
			delete(s.media, key)
		}
		for _, w := range f.waiters {
			w(localPath, err)
		}
	}
	s.async(func(ctx context.Context, c *api.Client) func() {
		var localPath string
		var err error
		if saved == nil {
			localPath, err = cacheMedia(ctx, c, dir, name)
		} else {
			localPath, err = saved.save(ctx, c, dir, name)
		}
		return func() { finish(localPath, err) }
	}, func() { finish("", context.Canceled) })
}

func uploadFile(ctx context.Context, c *api.Client, path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	return upload(ctx, c, filepath.Base(path), f)
}

func upload(ctx context.Context, c *api.Client, name string, r io.Reader) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, uploadTimeout)
	defer cancel()
	return c.UploadMedia(ctx, name, r)
}

func cacheMedia(ctx context.Context, c *api.Client, dir, name string) (string, error) {
	localPath := filepath.Join(dir, name)
	if isFile(localPath) {
		return localPath, nil
	}
	tmp, err := downloadTemp(ctx, c, dir, name)
	if err != nil {
		return "", err
	}
	if err := os.Rename(tmp, localPath); err != nil {
		_ = os.Remove(tmp)
		return "", wrap("write media cache", err)
	}
	return localPath, nil
}

func downloadTemp(ctx context.Context, c *api.Client, dir, name string) (string, error) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", wrap("create media cache", err)
	}
	tmp, err := os.CreateTemp(dir, "download-*.part")
	if err != nil {
		return "", wrap("create media cache", err)
	}
	ctx, cancel := context.WithTimeout(ctx, downloadTimeout)
	defer cancel()
	_, err = c.DownloadMedia(ctx, name, tmp)
	if closeErr := wrap("write media cache", tmp.Close()); err == nil {
		err = closeErr
	}
	if err != nil {
		_ = os.Remove(tmp.Name())
		return "", err
	}
	if err := markDownloaded(tmp.Name()); err != nil {
		log.Printf("store: mark %s as downloaded: %v", name, err)
	}
	return tmp.Name(), nil
}

func isFile(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.Mode().IsRegular()
}

func mediaName(mediaPath string) (string, error) {
	name := mediaPath
	if i := strings.LastIndexAny(mediaPath, `/\`); i >= 0 {
		name = mediaPath[i+1:]
	}
	if name == "" || name == "." || name == ".." {
		return "", fmt.Errorf("invalid media path %q", mediaPath)
	}
	return name, nil
}
