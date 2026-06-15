package llm

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestChatHappyPath(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/chat/completions" {
			t.Fatalf("unexpected path %s", r.URL.Path)
		}
		if r.Header.Get("Authorization") != "Bearer k" {
			t.Fatalf("missing bearer")
		}
		body, _ := io.ReadAll(r.Body)
		if !strings.Contains(string(body), `"model":"strong"`) {
			t.Fatalf("model not sent: %s", body)
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"choices": []map[string]any{{
				"message": map[string]string{"content": "```json\n{\"ok\":true}\n```"},
			}},
		})
	}))
	defer srv.Close()

	c := New(srv.URL, "k", 2*time.Second)
	got, err := c.Chat(context.Background(), "strong", "sys", "user")
	if err != nil {
		t.Fatal(err)
	}
	if got != `{"ok":true}` {
		t.Fatalf("fence not stripped: %q", got)
	}
}

func TestChatNon2xx(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, "model not found", http.StatusNotFound)
	}))
	defer srv.Close()
	c := New(srv.URL, "", time.Second)
	if _, err := c.Chat(context.Background(), "x", "s", "u"); err == nil {
		t.Fatal("expected error on 404")
	}
}
