package domain

import "time"

type AromaExplanation struct {
	Explanation string   `json:"explanation"`
	Families    []string `json:"families"`
}

type AromaTypeResult struct {
	AromaType   string
	Explanation string
	Families    []byte // JSON-encoded []string
	Gender      string // Gender enum value ("мужской"/"женский"/""), used to filter matched perfumes
	CompletedAt time.Time
}
