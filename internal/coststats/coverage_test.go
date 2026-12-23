package coststats

import (
	"github.com/irfan/orion/internal/failstats"
	"testing"
)

func TestCachePromptCoverage(t *testing.T) {
	const line = "2026/01/01 12:00:00 app: chat 1: turn usage tokens=10000 provider=openrouter prompt=10000 cached=800 cache_reported=1 cache_prompt="
	rec, ok := failstats.ParseTurnLine(line + "1000")
	if !ok || rec.Corrupt {
		t.Fatal("invalid fixture")
	}
	stat := Aggregate([]failstats.TurnRecord{rec}).Providers[0]
	if stat.CacheHitRate == nil || *stat.CacheHitRate != 0.8 || stat.CachePromptTokens != 1000 || stat.PromptTokens != 10000 {
		t.Fatalf("coverage: %+v", stat)
	}
	for _, bad := range []string{"799", "10001", "oops"} {
		r, _ := failstats.ParseTurnLine(line + bad)
		if !r.Corrupt {
			t.Errorf("accepted %q", bad)
		}
	}
}
