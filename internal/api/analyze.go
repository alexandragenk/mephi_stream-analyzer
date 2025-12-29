package api

import (
	"context"
	"encoding/json"
	"net/http"

	"github.com/alexandragenk/mephi_stream-analyzer/internal/model"
)

type AnalyzeHandler struct {
	Store interface {
		GetStats(ctx context.Context) (model.Stats, bool, error)
	}
}

func (h *AnalyzeHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.NotFound(w, r)
		return
	}

	st, ok, err := h.Store.GetStats(r.Context())
	if err != nil {
		http.Error(w, "failed to read stats", http.StatusInternalServerError)
		return
	}

	if !ok {
		st = model.Stats{}
	}

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_ = json.NewEncoder(w).Encode(st)
}
