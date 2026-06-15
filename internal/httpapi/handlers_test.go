package httpapi

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/zenkiet/zenloom/internal/config"
	"github.com/zenkiet/zenloom/internal/llm"
	"github.com/zenkiet/zenloom/internal/store"
)

func TestHealth(t *testing.T) {
	srv := newTestServer(t, func(_ *http.Request) string { return "" })
	defer srv.Close()

	res, err := http.Get(srv.URL + "/health")
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	if res.StatusCode != 200 {
		t.Fatalf("status=%d", res.StatusCode)
	}
}

func TestReadinessHappyPath(t *testing.T) {
	srv := newTestServer(t, func(_ *http.Request) string {
		return `{"ready":true,"size":"M","missing":[],"clarifications":[]}`
	})
	defer srv.Close()

	res, err := http.Post(srv.URL+"/readiness", "application/json",
		strings.NewReader(`{"story":"some ready story"}`))
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	if res.StatusCode != 200 {
		body, _ := io.ReadAll(res.Body)
		t.Fatalf("status=%d body=%s", res.StatusCode, body)
	}
}

func TestReadinessBadBody(t *testing.T) {
	srv := newTestServer(t, func(_ *http.Request) string { return "" })
	defer srv.Close()

	res, err := http.Post(srv.URL+"/readiness", "application/json", strings.NewReader(`{}`))
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	if res.StatusCode != 400 {
		t.Fatalf("status=%d", res.StatusCode)
	}
}

func TestBreakdownRetryOnInvalidThenSucceeds(t *testing.T) {
	var calls int
	srv := newTestServer(t, func(_ *http.Request) string {
		calls++
		if calls == 1 {
			return `not json`
		}
		return `{"story_summary":"x","tasks":[{"title":"t","type":"service","complexity":"S","acceptance_criteria":[],"test_requirements":[],"dependencies":[],"suggested_level":"junior"}],"risks":[]}`
	})
	defer srv.Close()

	res, err := http.Post(srv.URL+"/breakdown", "application/json",
		strings.NewReader(`{"story":"a ready story"}`))
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	if res.StatusCode != 200 {
		body, _ := io.ReadAll(res.Body)
		t.Fatalf("status=%d body=%s", res.StatusCode, body)
	}
	if calls != 2 {
		t.Fatalf("expected 2 llm calls (retry), got %d", calls)
	}

	var body map[string]any
	if err := json.NewDecoder(res.Body).Decode(&body); err != nil {
		t.Fatal(err)
	}
	if body["draft_id"] == nil {
		t.Fatal("missing draft_id")
	}
}

func TestFeedbackRequiresDraftID(t *testing.T) {
	srv := newTestServer(t, func(_ *http.Request) string { return "" })
	defer srv.Close()

	res, err := http.Post(srv.URL+"/feedback", "application/json", strings.NewReader(`{"approved":{}}`))
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	if res.StatusCode != 400 {
		t.Fatalf("status=%d", res.StatusCode)
	}
}

func newTestServer(t *testing.T, llmContent func(*http.Request) string) *httptest.Server {
	t.Helper()
	llmSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{
			"choices": []map[string]any{{
				"message": map[string]string{"content": llmContent(r)},
			}},
		})
	}))
	t.Cleanup(llmSrv.Close)

	st, err := store.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })

	cfg := config.Config{ModelStrong: "strong", ModelCheap: "cheap"}
	handler := New(cfg, llm.New(llmSrv.URL, "", 2*time.Second), st)
	return httptest.NewServer(handler)
}
