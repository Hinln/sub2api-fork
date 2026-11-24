package usagestats

import "time"

// AccountPoolStat is a privacy-safe aggregate of one account pool slice.
// It deliberately contains counts only: never account ids, names, credentials,
// proxies, group bindings or subscription data.
type AccountPoolStat struct {
	Platform    string `json:"platform,omitempty"`
	Type        string `json:"type,omitempty"`
	Total       int    `json:"total"`
	Available   int    `json:"available"`
	RateLimited int    `json:"rate_limited"`
	Errored     int    `json:"errored"`
	Paused      int    `json:"paused"`
	// Concurrency is the sum of per-account concurrency slots (capacity).
	Concurrency int `json:"concurrency"`
}

// AccountPoolPlatform is one platform with its per-type breakdown.
type AccountPoolPlatform struct {
	Platform    string           `json:"platform"`
	Total       int              `json:"total"`
	Available   int              `json:"available"`
	RateLimited int              `json:"rate_limited"`
	Errored     int              `json:"errored"`
	Paused      int              `json:"paused"`
	Concurrency int              `json:"concurrency"`
	Types       []AccountPoolStat `json:"types"`
}

// AccountPoolSummary is what the public account-pool page renders.
type AccountPoolSummary struct {
	GeneratedAt time.Time             `json:"generated_at"`
	Totals      AccountPoolStat       `json:"totals"`
	Types       []AccountPoolStat     `json:"types"`
	Platforms   []AccountPoolPlatform `json:"platforms"`
}
