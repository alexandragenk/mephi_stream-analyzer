package analytics

import (
	"context"
	"log"
	"math"
	"sync/atomic"
	"time"

	"github.com/alexandragenk/mephi_stream-analyzer/internal/metrics"
	"github.com/alexandragenk/mephi_stream-analyzer/internal/model"
)

type StatsStore interface {
	SaveStats(ctx context.Context, st model.Stats) error
}

type Worker struct {
	In      <-chan model.Ingest
	Store   StatsStore
	Dropped *uint64
}

func (w *Worker) Run(ctx context.Context) {
	log.Printf("analytics worker started")

	const windowN = 50

	var ring [windowN]float64
	var filled int
	var idx int
	var sum float64

	var st model.Stats
	st.WindowSize = windowN

	for {
		select {
		case <-ctx.Done():
			log.Printf("analytics worker stopped")
			return

		case ev := <-w.In:
			// ---- basic snapshot fields ----
			st.Count++
			st.LastRPS = ev.RPS
			st.UpdatedAt = time.Now().Unix()
			if w.Dropped != nil {
				st.Dropped = atomic.LoadUint64(w.Dropped)
			}

			// ---- sliding window update ----
			if filled < windowN {
				ring[idx] = ev.RPS
				sum += ev.RPS
				filled++
				idx++
			} else {
				old := ring[idx]
				ring[idx] = ev.RPS
				sum = sum - old + ev.RPS
				idx++
			}
			if idx == windowN {
				idx = 0
			}

			// ---- mean (rolling average) ----
			if filled > 0 {
				st.RollingAvg = sum / float64(filled)
			} else {
				st.RollingAvg = 0
			}

			// ---- std deviation ----
			var variance float64
			if filled > 1 {
				for i := 0; i < filled; i++ {
					diff := ring[i] - st.RollingAvg
					variance += diff * diff
				}
				variance /= float64(filled)
				st.StdDev = math.Sqrt(variance)
			} else {
				st.StdDev = 0
			}

			// ---- z-score + anomaly ----
			if st.StdDev > 0 {
				st.ZScore = (ev.RPS - st.RollingAvg) / st.StdDev
			} else {
				st.ZScore = 0
			}

			st.Anomaly = math.Abs(st.ZScore) > 2

			// ---- save snapshot ----
			if err := w.Store.SaveStats(ctx, st); err != nil {
				log.Printf("save stats failed: %v", err)
			}
			metrics.RollingAvgRPS.Set(st.RollingAvg)
			metrics.StdDevRPS.Set(st.StdDev)
			metrics.ZScoreRPS.Set(st.ZScore)
			if st.Anomaly {
				metrics.Anomaly.Set(1)
			} else {
				metrics.Anomaly.Set(0)
			}

		}
	}
}
