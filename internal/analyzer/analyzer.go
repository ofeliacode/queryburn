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

type Options struct {
	MinDurationMS  int64
	MinReadBytes   int64
	MinMemoryBytes int64
}

func DefaultOptions() Options {
	return Options{
		MinDurationMS:  30_000,
		MinReadBytes:   500_000_000_000,
		MinMemoryBytes: 10_000_000_000,
	}
}

func Analyze(rows []clickhouse.QueryLogRow) []Finding {
	return AnalyzeWithOptions(rows, DefaultOptions())
}

func AnalyzeWithOptions(rows []clickhouse.QueryLogRow, opts Options) []Finding {
	findings := make([]Finding, 0, len(rows))
	for _, row := range rows {
		reasons := reasons(row, opts)
		if len(reasons) == 0 {
			continue
		}
		findings = append(findings, Finding{
			Row:      row,
			Reasons:  reasons,
			Severity: severity(row, opts),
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

func reasons(row clickhouse.QueryLogRow, opts Options) []string {
	var out []string
	if row.ReadBytes >= opts.MinReadBytes && row.ResultRows < 10_000 {
		out = append(out, "huge scan for a small result")
	}
	if row.ReadBytes >= opts.MinReadBytes {
		out = append(out, fmt.Sprintf("read more than %s", formatBytes(opts.MinReadBytes)))
	}
	if row.MemoryUsage >= opts.MinMemoryBytes {
		out = append(out, fmt.Sprintf("used more than %s memory", formatBytes(opts.MinMemoryBytes)))
	}
	if row.QueryDurationMS >= opts.MinDurationMS {
		out = append(out, fmt.Sprintf("ran longer than %s", formatDurationMS(opts.MinDurationMS)))
	}
	return out
}

func severity(row clickhouse.QueryLogRow, opts Options) string {
	if row.ReadBytes >= opts.MinReadBytes*4 || row.MemoryUsage >= opts.MinMemoryBytes*4 || row.QueryDurationMS >= opts.MinDurationMS*4 {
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
