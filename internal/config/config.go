// Package config holds runtime settings.
package config

import "time"

type Config struct {
	EntryURL   string
	OutputPath string
	Checkpoint string
	Selectors  string // optional JSON file overriding the built-in selectors
	DumpDir    string // if set, rendered product HTML is saved here
	ChromePath string
	UserAgent  string // empty keeps the browser's own user agent
	Limit      int
	Workers    int
	Retries    int
	MaxPages   int // listing pages to visit at most
	Delay      time.Duration
	Timeout    time.Duration
	Headless   bool
}
