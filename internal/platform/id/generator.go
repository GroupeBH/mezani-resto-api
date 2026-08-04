package id

import (
	"fmt"
	"sync/atomic"
	"time"
)

type Generator interface {
	New(prefix string) string
}

type TimestampGenerator struct{}

var lastTimestamp atomic.Int64

func (TimestampGenerator) New(prefix string) string {
	for {
		next := time.Now().UTC().UnixNano()
		previous := lastTimestamp.Load()
		if next <= previous {
			next = previous + 1
		}
		if lastTimestamp.CompareAndSwap(previous, next) {
			return fmt.Sprintf("%s_%d", prefix, next)
		}
	}
}
