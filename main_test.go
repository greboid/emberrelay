package main

import (
	"errors"
	"fmt"
	"testing"
	"time"
)

func TestNextRetry(t *testing.T) {
	failed := errors.New("status 502")
	tests := []struct {
		name               string
		previous, interval time.Duration
		err                error
		want               time.Duration
	}{
		{"success resets", 4 * time.Minute, time.Hour, nil, 0},
		{"first failure", 0, time.Hour, failed, 30 * time.Second},
		{"doubles", 30 * time.Second, time.Hour, failed, time.Minute},
		{"capped at interval", 40 * time.Minute, time.Hour, failed, time.Hour},
		{"short interval", 0, 10 * time.Second, failed, 10 * time.Second},
		{"rate limited", time.Minute, time.Hour, fmt.Errorf("GET /x: %w", errRateLimited), 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := nextRetry(tt.previous, tt.interval, tt.err); got != tt.want {
				t.Errorf("got %s, want %s", got, tt.want)
			}
		})
	}
}
