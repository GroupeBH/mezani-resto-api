package id

import (
	"fmt"
	"time"
)

type Generator interface {
	New(prefix string) string
}

type TimestampGenerator struct{}

func (TimestampGenerator) New(prefix string) string {
	return fmt.Sprintf("%s_%d", prefix, time.Now().UTC().UnixNano())
}
