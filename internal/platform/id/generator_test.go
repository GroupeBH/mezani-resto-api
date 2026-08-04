package id

import "testing"

func TestTimestampGeneratorNeverRepeatsWithinProcess(t *testing.T) {
	generator := TimestampGenerator{}
	seen := make(map[string]struct{}, 10_000)
	for range 10_000 {
		value := generator.New("establishment")
		if _, exists := seen[value]; exists {
			t.Fatalf("duplicate id %q", value)
		}
		seen[value] = struct{}{}
	}
}
