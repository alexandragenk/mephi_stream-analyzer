package metrics

import "github.com/prometheus/client_golang/prometheus"

var (
	IngestRequests = prometheus.NewCounter(prometheus.CounterOpts{
		Name: "ingest_requests_total",
		Help: "Total number of /ingest requests received",
	})

	IngestBadRequests = prometheus.NewCounter(prometheus.CounterOpts{
		Name: "ingest_bad_requests_total",
		Help: "Total number of invalid /ingest requests",
	})

	EventsDropped = prometheus.NewCounter(prometheus.CounterOpts{
		Name: "events_dropped_total",
		Help: "Total number of ingested events dropped due to full channel buffer",
	})

	RollingAvgRPS = prometheus.NewGauge(prometheus.GaugeOpts{
		Name: "analytics_rolling_avg_rps",
		Help: "Rolling average RPS over last N events",
	})

	StdDevRPS = prometheus.NewGauge(prometheus.GaugeOpts{
		Name: "analytics_stddev_rps",
		Help: "Stddev RPS over last N events",
	})

	ZScoreRPS = prometheus.NewGauge(prometheus.GaugeOpts{
		Name: "analytics_zscore_rps",
		Help: "Z-score of last RPS relative to rolling window",
	})

	Anomaly = prometheus.NewGauge(prometheus.GaugeOpts{
		Name: "analytics_anomaly",
		Help: "1 if last event is anomaly, else 0",
	})
)

func Register() {
	prometheus.MustRegister(
		IngestRequests,
		IngestBadRequests,
		EventsDropped,
		RollingAvgRPS,
		StdDevRPS,
		ZScoreRPS,
		Anomaly,
	)
}
