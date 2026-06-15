package httpapi

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"

	"github.com/zenkiet/zenloom/internal/breakdown"
	"github.com/zenkiet/zenloom/internal/llm"
	"github.com/zenkiet/zenloom/internal/prompt"
	"github.com/zenkiet/zenloom/internal/store"
)

type API struct {
	llm         *llm.Client
	store       *store.Store
	modelStrong string
	modelCheap  string
}

func (a *API) health(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (a *API) readiness(w http.ResponseWriter, r *http.Request) {
	story, err := readStory(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	var out breakdown.Readiness
	if err := structured(r.Context(), a.llm, a.modelCheap, prompt.SystemReadiness, story, &out); err != nil {
		slog.Error("readiness", "id", RequestID(r.Context()), "err", err)
		writeError(w, http.StatusBadGateway, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, out)
}

func (a *API) breakdown(w http.ResponseWriter, r *http.Request) {
	story, err := readStory(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	var out breakdown.Breakdown
	if err := structured(r.Context(), a.llm, a.modelStrong, prompt.SystemBreakdown, story, &out); err != nil {
		slog.Error("breakdown", "id", RequestID(r.Context()), "err", err)
		writeError(w, http.StatusBadGateway, err.Error())
		return
	}
	draftID := newDraftID()
	if err := a.store.AppendDraft(map[string]any{
		"draft_id": draftID,
		"story":    story,
		"draft":    out,
	}); err != nil {
		slog.Error("append draft", "id", RequestID(r.Context()), "err", err)
		writeError(w, http.StatusInternalServerError, "store unavailable")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"draft_id":      draftID,
		"story_summary": out.StorySummary,
		"tasks":         out.Tasks,
		"risks":         out.Risks,
	})
}

func (a *API) feedback(w http.ResponseWriter, r *http.Request) {
	var body struct {
		DraftID  string             `json:"draft_id"`
		Approved breakdown.Breakdown `json:"approved"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeError(w, http.StatusBadRequest, "invalid body")
		return
	}
	if body.DraftID == "" {
		writeError(w, http.StatusBadRequest, "draft_id required")
		return
	}
	if issues := body.Approved.Validate(); len(issues) > 0 {
		writeError(w, http.StatusBadRequest, "approved invalid: "+joinIssues(issues))
		return
	}
	if err := a.store.AppendApproved(map[string]any{
		"draft_id": body.DraftID,
		"approved": body.Approved,
	}); err != nil {
		slog.Error("append approved", "id", RequestID(r.Context()), "err", err)
		writeError(w, http.StatusInternalServerError, "store unavailable")
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func readStory(r *http.Request) (string, error) {
	var body struct {
		Story string `json:"story"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		return "", errors.New("invalid body")
	}
	if body.Story == "" {
		return "", errors.New("story required")
	}
	return body.Story, nil
}

func newDraftID() string {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "draft"
	}
	return hex.EncodeToString(b[:])
}

func joinIssues(issues []string) string {
	if len(issues) == 0 {
		return ""
	}
	out := issues[0]
	for _, s := range issues[1:] {
		out += "; " + s
	}
	return out
}
