package store_test

import (
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/theopenbee/openbee/desktop/internal/fakeapi"
)

func streamGet(t *testing.T, url, byteRange string) (*http.Response, string) {
	t.Helper()
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		t.Fatal(err)
	}
	if byteRange != "" {
		req.Header.Set("Range", byteRange)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	return resp, string(body)
}

func TestMediaStreamServesRanges(t *testing.T) {
	st, fake, _ := loaded(t, func(st *fakeapi.State) {
		team(st)
		st.Media["m1_clip.mp4"] = []byte("0123456789")
	})
	url, err := st.MediaStreamURL("uploads/m1_clip.mp4")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(url, "http://127.0.0.1:") || !strings.HasSuffix(url, "/m1_clip.mp4") {
		t.Fatalf("stream url = %q, want a loopback url of the file", url)
	}
	if again, _ := st.MediaStreamURL("m1_clip.mp4"); again != url {
		t.Fatalf("second url = %q, want %q", again, url)
	}

	resp, body := streamGet(t, url, "bytes=2-5")
	if resp.StatusCode != http.StatusPartialContent || body != "2345" {
		t.Fatalf("range = %d %q, want 206 \"2345\"", resp.StatusCode, body)
	}
	if got := resp.Header.Get("Content-Range"); got != "bytes 2-5/10" {
		t.Fatalf("Content-Range = %q", got)
	}
	if got := resp.Header.Get("Content-Type"); got != "video/mp4" {
		t.Fatalf("Content-Type = %q, want video/mp4", got)
	}
	resp, body = streamGet(t, url, "")
	if resp.StatusCode != http.StatusOK || body != "0123456789" {
		t.Fatalf("whole file = %d %q", resp.StatusCode, body)
	}
	if n := countCalls(fake, "GET", "/api/local/media/m1_clip.mp4"); n != 2 {
		t.Fatalf("upstream calls = %d, want one per request", n)
	}

	key := strings.Split(strings.TrimPrefix(url, "http://"), "/")[1]
	if resp, _ := streamGet(t, strings.Replace(url, key, "wrong", 1), ""); resp.StatusCode != http.StatusNotFound {
		t.Fatalf("wrong key = %d, want 404", resp.StatusCode)
	}
	if resp, _ := streamGet(t, strings.TrimSuffix(url, "m1_clip.mp4")+"gone.mp4", ""); resp.StatusCode != http.StatusNotFound {
		t.Fatalf("missing file = %d, want the upstream 404", resp.StatusCode)
	}

	st.Logout()
	if resp, _ := streamGet(t, url, ""); resp.StatusCode != http.StatusNotFound {
		t.Fatalf("after sign-out = %d, want the old url gone", resp.StatusCode)
	}
}

func TestProbeMedia(t *testing.T) {
	st, _, fix := loaded(t, func(st *fakeapi.State) {
		team(st)
		st.Media["m1_clip.mp4"] = []byte("0123456789")
	})
	errs := map[string]error{}
	for _, name := range []string{"m1_clip.mp4", "gone.mp4"} {
		st.ProbeMedia(name, func(err error) { errs[name] = err })
	}
	fix.Settle(t)
	if len(errs) != 2 || errs["m1_clip.mp4"] != nil || errs["gone.mp4"] == nil {
		t.Fatalf("probe errors = %v, want only gone.mp4 to fail", errs)
	}
}
