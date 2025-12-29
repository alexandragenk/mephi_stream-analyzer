package api

import (
	"encoding/json"
	"log"
	"net/http"
	"sync/atomic"

	"github.com/alexandragenk/mephi_stream-analyzer/internal/metrics"
	"github.com/alexandragenk/mephi_stream-analyzer/internal/model"
	"github.com/alexandragenk/mephi_stream-analyzer/internal/storage"
)

type IngestHandler struct {
	Store   *storage.RedisStore
	Events  chan<- model.Ingest
	Dropped *uint64
}

func (h *IngestHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	metrics.IngestRequests.Inc()
	if r.Method != http.MethodPost {
		http.NotFound(w, r)
		return
	}

	var req model.Ingest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid json", http.StatusBadRequest)
		metrics.IngestBadRequests.Inc()
		return
	}

	if req.Timestamp <= 0 || req.Device == "" || req.CPU < 0 || req.RPS < 0 {
		http.Error(w, "invalid payload", http.StatusBadRequest)
		metrics.IngestBadRequests.Inc()
		return
	}

	if err := h.Store.SaveLast(r.Context(), req); err != nil {
		http.Error(w, "redis save failed", http.StatusBadRequest)
		log.Printf("redis save failed: %v", err)
		metrics.IngestBadRequests.Inc()
		return
	}
	select {
	case h.Events <- req:
	default:
		atomic.AddUint64(h.Dropped, 1)
		metrics.EventsDropped.Inc()
	}

	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(http.StatusAccepted)
	_, _ = w.Write([]byte("ok\n"))
}
