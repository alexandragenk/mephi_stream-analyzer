package model

type Stats struct {
	Count     uint64  `json:"count"`
	LastRPS   float64 `json:"last_rps"`
	UpdatedAt int64   `json:"updated_at"`
	Dropped   uint64  `json:"dropped"`

	WindowSize uint32  `json:"window_size"`
	RollingAvg float64 `json:"rolling_avg"`

	StdDev  float64 `json:"stddev"`
	ZScore  float64 `json:"z_score"`
	Anomaly bool    `json:"anomaly"`
}
