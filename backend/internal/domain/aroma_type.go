package domain

import "time"

type AromaExplanation struct {
	Explanation string   `json:"explanation"`
	Families    []string `json:"families"`
}

type AromaTypeResult struct {
	AromaType   string
	Explanation string
	Families    []byte    // JSON-encoded []string
	CompletedAt time.Time
}
