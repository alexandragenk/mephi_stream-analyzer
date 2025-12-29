package analytics

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/alexandragenk/mephi_stream-analyzer/internal/model"
)

type memStore struct {
	mu    sync.Mutex
	last  model.Stats
	calls int
	ch    chan model.Stats
}

func newMemStore() *memStore {
	return &memStore{ch: make(chan model.Stats, 1000)}
}

func (m *memStore) SaveStats(ctx context.Context, st model.Stats) error {
	m.mu.Lock()
	m.last = st
	m.calls++
	m.mu.Unlock()

	select {
	case m.ch <- st:
	default:
	}
	return nil
}

func waitFor(t *testing.T, store *memStore, cond func(model.Stats) bool) model.Stats {
	t.Helper()
	timeout := time.After(2 * time.Second)

	for {
		select {
		case st := <-store.ch:
			if cond(st) {
				return st
			}
		case <-timeout:
			t.Fatal("timeout waiting for expected stats")
		}
	}
}

func TestRollingAverage_Computed(t *testing.T) {
	events := make(chan model.Ingest, 1000)
	store := newMemStore()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	w := &Worker{
		In:    events,
		Store: store,
	}
	go w.Run(ctx)

	values := []float64{100, 110, 105, 115, 120, 95, 100, 105, 110, 115}
	expectedAvg := 107.5

	for i, v := range values {
		events <- model.Ingest{
			Timestamp: int64(i + 1),
			Device:    "dev-1",
			CPU:       0.1,
			RPS:       v,
		}
	}

	st := waitFor(t, store, func(s model.Stats) bool {
		return s.Count >= uint64(len(values))
	})

	tolerance := 0.1
	if st.RollingAvg < expectedAvg-tolerance || st.RollingAvg > expectedAvg+tolerance {
		t.Fatalf("expected rolling_avg ~%.2f, got %.2f", expectedAvg, st.RollingAvg)
	}
}

func TestZScore_AnomalyDetected(t *testing.T) {
	events := make(chan model.Ingest, 2000)
	store := newMemStore()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	w := &Worker{
		In:    events,
		Store: store,
	}
	go w.Run(ctx)

	for i := 1; i <= 50; i++ {
		events <- model.Ingest{
			Timestamp: int64(i),
			Device:    "dev-1",
			CPU:       0.1,
			RPS:       100,
		}
	}

	events <- model.Ingest{
		Timestamp: 999,
		Device:    "dev-1",
		CPU:       0.1,
		RPS:       300,
	}

	st := waitFor(t, store, func(s model.Stats) bool {
		return s.LastRPS == 300 && s.Anomaly
	})

	if st.ZScore <= 2 && st.ZScore >= -2 {
		t.Fatalf("expected |z_score| > 2, got z=%.4f (avg=%.4f std=%.4f)", st.ZScore, st.RollingAvg, st.StdDev)
	}
	if !st.Anomaly {
		t.Fatalf("expected anomaly=true, got false")
	}
}
