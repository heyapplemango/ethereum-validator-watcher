package chainwatcher

import "time"

const (
	maxRetries    = 3
	retryInterval = 5 * time.Second
)

const (
	OldestEpochIndex = 0
	PrevEpochIndex   = 1
	WatchEpochIndex  = 2
	NextEpochIndex   = 3
)
