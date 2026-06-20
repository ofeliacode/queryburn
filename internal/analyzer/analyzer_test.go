package analyzer

import (
	"strings"
	"testing"

	"github.com/ofeliacode/queryburn/internal/clickhouse"
)

func TestAnalyzeFindsWastefulQuery(t *testing.T) {
	findings := Analyze([]clickhouse.QueryLogRow{
		{
			User:                "metabase",
			QueryDurationMS:     42_000,
			ReadBytes:           840_000_000_000,
			MemoryUsage:         18_000_000_000,
			ResultRows:          134,
			NormalizedQueryHash: "123",
			Query:               "SELECT count() FROM events",
		},
	})

	if len(findings) != 1 {
		t.Fatalf("expected 1 finding, got %d", len(findings))
	}

	text := strings.Join(findings[0].Reasons, ",")
	if !strings.Contains(text, "huge scan") {
		t.Fatalf("expected huge scan reason, got %q", text)
	}
	if got := findings[0].DedupeKey(); got != "fingerprint:123" {
		t.Fatalf("unexpected dedupe key: %s", got)
	}
}

func TestAnalyzeIgnoresCheapQuery(t *testing.T) {
	findings := Analyze([]clickhouse.QueryLogRow{
		{
			QueryDurationMS: 10,
			ReadBytes:       1024,
			MemoryUsage:     2048,
			ResultRows:      1,
			Query:           "SELECT 1",
		},
	})

	if len(findings) != 0 {
		t.Fatalf("expected no findings, got %d", len(findings))
	}
}
