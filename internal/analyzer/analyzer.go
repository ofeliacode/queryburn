package analyzer

import (
	"fmt"
	"strings"

	"github.com/ofeliacode/queryburn/internal/clickhouse"
)

type Finding struct {
	Row      clickhouse.QueryLogRow
	Reasons  []string
	Severity string
}

func Analyze(rows []clickhouse.QueryLogRow) []Finding {
	findings := make([]Finding, 0, len(rows))
	for _, row := range rows {
		reasons := reasons(row)
		if len(reasons) == 0 {
			continue
		}
		findings = append(findings, Finding{
			Row:      row,
			Reasons:  reasons,
			Severity: severity(row),
		})
	}
	return findings
}

func (f Finding) DedupeKey() string {
	if f.Row.NormalizedQueryHash != "" && f.Row.NormalizedQueryHash != "0" {
		return "fingerprint:" + f.Row.NormalizedQueryHash
	}
	return "query:" + f.Row.QueryID
}

func reasons(row clickhouse.QueryLogRow) []string {
	var out []string
	if row.ReadBytes >= 500_000_000_000 && row.ResultRows < 10_000 {
		out = append(out, "huge scan for a small result")
	}
	if row.ReadBytes >= 500_000_000_000 {
		out = append(out, "read more than 500 GB")
	}
	if row.MemoryUsage >= 10_000_000_000 {
		out = append(out, "used more than 10 GB memory")
	}
	if row.QueryDurationMS >= 30_000 {
		out = append(out, "ran longer than 30 seconds")
	}
	return out
}

func severity(row clickhouse.QueryLogRow) string {
	if row.ReadBytes >= 2_000_000_000_000 || row.MemoryUsage >= 50_000_000_000 || row.QueryDurationMS >= 120_000 {
		return "critical"
	}
	return "warning"
}

func FormatConsole(findings []Finding, window fmt.Stringer) string {
	var b strings.Builder
	fmt.Fprintf(&b, "Expensive ClickHouse queries in the last %s\n\n", window.String())
	for i, finding := range findings {
		row := finding.Row
		fmt.Fprintf(&b, "%d. severity=%s user=%s duration=%s read=%s memory=%s result_rows=%d\n",
			i+1,
			finding.Severity,
			blank(row.User, "unknown"),
			formatDurationMS(row.QueryDurationMS),
			formatBytes(row.ReadBytes),
			formatBytes(row.MemoryUsage),
			row.ResultRows,
		)
		fmt.Fprintf(&b, "   reason: %s\n", strings.Join(finding.Reasons, ", "))
		if row.NormalizedQueryHash != "" {
			fmt.Fprintf(&b, "   fingerprint: %s\n", row.NormalizedQueryHash)
		}
		fmt.Fprintf(&b, "   query: %s\n\n", truncate(oneLine(row.Query), 220))
	}
	return b.String()
}

func formatDurationMS(ms int64) string {
	if ms < 1000 {
		return fmt.Sprintf("%dms", ms)
	}
	return fmt.Sprintf("%.1fs", float64(ms)/1000)
}

func formatBytes(bytes int64) string {
	const unit = 1000
	if bytes < unit {
		return fmt.Sprintf("%dB", bytes)
	}
	div, exp := int64(unit), 0
	for n := bytes / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f%cB", float64(bytes)/float64(div), "kMGTPE"[exp])
}

func oneLine(value string) string {
	return strings.Join(strings.Fields(value), " ")
}

func truncate(value string, max int) string {
	if len(value) <= max {
		return value
	}
	return value[:max-3] + "..."
}

func blank(value, fallback string) string {
	if strings.TrimSpace(value) == "" {
		return fallback
	}
	return value
}
