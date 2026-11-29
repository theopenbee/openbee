package store

import (
	"context"
	"crypto/rand"
	"errors"
	"io"
	"log"
	"net"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/theopenbee/openbee/desktop/internal/api"
)

const streamHeaderTimeout = 30 * time.Second

var streamHeaders = []string{"Content-Type", "Content-Length", "Content-Range", "Accept-Ranges", "Last-Modified", "ETag"}

type mediaStreams struct {
	mu     sync.Mutex
	base   string
	routes map[string]*api.Client
}

func (s *Store) initStreams() {
	s.streams = &mediaStreams{routes: map[string]*api.Client{}}
	s.resets = append(s.resets, s.streams.clear)
}

func (m *mediaStreams) clear() {
	m.mu.Lock()
	defer m.mu.Unlock()
	clear(m.routes)
}

func (s *Store) MediaStreamURL(mediaPath string) (string, error) {
	name, err := mediaName(mediaPath)
	if err != nil {
		return "", err
	}
	m := s.streams
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.base == "" {
		if err := m.listen(); err != nil {
			return "", err
		}
	}
	key := ""
	for k, c := range m.routes {
		if c == s.sess.client {
			key = k
		}
	}
	if key == "" {
		key = rand.Text()
		m.routes[key] = s.sess.client
	}
	return m.base + "/" + key + "/" + url.PathEscape(name), nil
}

func (m *mediaStreams) listen() error {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return wrap("start media stream", err)
	}
	srv := &http.Server{Handler: http.HandlerFunc(m.serve), ReadHeaderTimeout: streamHeaderTimeout}
	go func() {
		if err := srv.Serve(ln); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Printf("store: media stream: %v", err)
		}
	}()
	m.base = "http://" + ln.Addr().String()
	return nil
}

func (m *mediaStreams) client(key string) *api.Client {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.routes[key]
}

func (m *mediaStreams) serve(w http.ResponseWriter, r *http.Request) {
	key, name, ok := strings.Cut(strings.TrimPrefix(r.URL.Path, "/"), "/")
	c := m.client(key)
	if !ok || c == nil || (r.Method != http.MethodGet && r.Method != http.MethodHead) {
		http.NotFound(w, r)
		return
	}
	resp, err := c.StreamMedia(r.Context(), name, r.Header.Get("Range"))
	if err != nil {
		var apiErr *api.Error
		if errors.As(err, &apiErr) {
			http.Error(w, apiErr.Message, apiErr.Status)
			return
		}
		if !errors.Is(err, context.Canceled) {
			log.Printf("store: stream %s: %v", name, err)
		}
		http.Error(w, "upstream unavailable", http.StatusBadGateway)
		return
	}
	defer resp.Body.Close()
	for _, h := range streamHeaders {
		if v := resp.Header.Get(h); v != "" {
			w.Header().Set(h, v)
		}
	}
	w.WriteHeader(resp.StatusCode)
	if r.Method == http.MethodHead {
		return
	}
	_, _ = io.Copy(w, resp.Body)
}

func (s *Store) ProbeMedia(mediaPath string, done func(err error)) {
	s.async(func(ctx context.Context, c *api.Client) func() {
		resp, err := c.StreamMedia(ctx, mediaPath, "bytes=0-0")
		if err == nil {
			resp.Body.Close()
		}
		return func() { done(err) }
	}, func() { done(context.Canceled) })
}
