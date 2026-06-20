package clickhouse

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

type HTTPClient struct {
	endpoint string
	username string
	password string
	client   *http.Client
}

type QueryOptions struct {
	Window         time.Duration
	MinDurationMS  int64
	MinReadBytes   int64
	MinMemoryBytes int64
	Limit          int
}

type QueryLogRow struct {
	EventTime           string `json:"event_time"`
	QueryID             string `json:"query_id"`
	User                string `json:"user"`
	ClientName          string `json:"client_name"`
	QueryKind           string `json:"query_kind"`
	QueryDurationMS     int64  `json:"query_duration_ms"`
	ReadRows            int64  `json:"read_rows"`
	ReadBytes           int64  `json:"read_bytes"`
	ResultRows          int64  `json:"result_rows"`
	ResultBytes         int64  `json:"result_bytes"`
	MemoryUsage         int64  `json:"memory_usage"`
	NormalizedQueryHash string `json:"normalized_query_hash"`
	Query               string `json:"query"`
}

func NewHTTPClient(dsn string) (*HTTPClient, error) {
	parsed, err := url.Parse(dsn)
	if err != nil {
		return nil, err
	}
	if parsed.Scheme != "http" && parsed.Scheme != "https" {
		return nil, fmt.Errorf("ClickHouse DSN must use http or https")
	}

	username := ""
	password := ""
	if parsed.User != nil {
		username = parsed.User.Username()
		password, _ = parsed.User.Password()
		parsed.User = nil
	}

	if database := strings.Trim(parsed.Path, "/"); database != "" {
		values := parsed.Query()
		if values.Get("database") == "" {
			values.Set("database", database)
		}
		parsed.RawQuery = values.Encode()
		parsed.Path = "/"
	}

	return &HTTPClient{
		endpoint: parsed.String(),
		username: username,
		password: password,
		client:   &http.Client{},
	}, nil
}

func (c *HTTPClient) ExpensiveQueries(ctx context.Context, opts QueryOptions) ([]QueryLogRow, error) {
	if opts.Limit <= 0 {
		opts.Limit = 20
	}

	query := fmt.Sprintf(`
SELECT
    event_time,
    query_id,
    user,
    client_name,
    query_kind,
    query_duration_ms,
    read_rows,
    read_bytes,
    result_rows,
    result_bytes,
    memory_usage,
    toString(normalized_query_hash) AS normalized_query_hash,
    query
FROM system.query_log
WHERE
    type = 'QueryFinish'
    AND event_time >= now() - INTERVAL %d SECOND
    AND (
        query_duration_ms >= %d
        OR read_bytes >= %d
        OR memory_usage >= %d
    )
ORDER BY
    greatest(
        query_duration_ms / %d,
        read_bytes / %d,
        memory_usage / %d
    ) DESC
LIMIT %d
FORMAT JSONEachRow
`, int64(opts.Window.Seconds()), opts.MinDurationMS, opts.MinReadBytes, opts.MinMemoryBytes, safeDiv(opts.MinDurationMS), safeDiv(opts.MinReadBytes), safeDiv(opts.MinMemoryBytes), opts.Limit)

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.endpoint, bytes.NewBufferString(query))
	if err != nil {
		return nil, err
	}
	if c.username != "" {
		req.SetBasicAuth(c.username, c.password)
	}

	res, err := c.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()

	if res.StatusCode < 200 || res.StatusCode > 299 {
		body, _ := io.ReadAll(io.LimitReader(res.Body, 4096))
		return nil, fmt.Errorf("ClickHouse returned %s: %s", res.Status, strings.TrimSpace(string(body)))
	}

	var rows []QueryLogRow
	scanner := bufio.NewScanner(res.Body)
	scanner.Buffer(make([]byte, 64*1024), 8*1024*1024)
	for scanner.Scan() {
		line := bytes.TrimSpace(scanner.Bytes())
		if len(line) == 0 {
			continue
		}
		var row QueryLogRow
		if err := json.Unmarshal(line, &row); err != nil {
			return nil, err
		}
		rows = append(rows, row)
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	return rows, nil
}

func safeDiv(value int64) int64 {
	if value <= 0 {
		return 1
	}
	return value
}
