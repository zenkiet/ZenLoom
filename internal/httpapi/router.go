package httpapi

import (
	"net/http"

	"github.com/zenkiet/zenloom/internal/config"
	"github.com/zenkiet/zenloom/internal/llm"
	"github.com/zenkiet/zenloom/internal/store"
)

func New(cfg config.Config, c *llm.Client, s *store.Store) http.Handler {
	api := &API{
		llm:         c,
		store:       s,
		modelStrong: cfg.ModelStrong,
		modelCheap:  cfg.ModelCheap,
	}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", api.health)
	mux.HandleFunc("POST /readiness", api.readiness)
	mux.HandleFunc("POST /breakdown", api.breakdown)
	mux.HandleFunc("POST /feedback", api.feedback)

	return withRecover(withRequestID(withLogging(http.MaxBytesHandler(mux, 1<<20))))
}
