package model

type Ingest struct {
	Timestamp int64   `json:"ts"`
	Device    string  `json:"device"`
	CPU       float64 `json:"cpu"`
	RPS       float64 `json:"rps"`
}
