package alerts

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/ofeliacode/queryburn/internal/analyzer"
)

type Telegram struct {
	token  string
	chatID string
	client *http.Client
}

func NewTelegram(token, chatID string) *Telegram {
	return &Telegram{token: token, chatID: chatID, client: &http.Client{}}
}

func (t *Telegram) Send(ctx context.Context, text string) error {
	payload := struct {
		ChatID                string `json:"chat_id"`
		Text                  string `json:"text"`
		DisableWebPagePreview bool   `json:"disable_web_page_preview"`
	}{
		ChatID:                t.chatID,
		Text:                  text,
		DisableWebPagePreview: true,
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return err
	}

	url := fmt.Sprintf("https://api.telegram.org/bot%s/sendMessage", t.token)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")

	res, err := t.client.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()

	if res.StatusCode < 200 || res.StatusCode > 299 {
		resp, _ := io.ReadAll(io.LimitReader(res.Body, 4096))
		return fmt.Errorf("Telegram returned %s: %s", res.Status, strings.TrimSpace(string(resp)))
	}
	return nil
}

func FormatTelegram(f analyzer.Finding) string {
	row := f.Row
	return fmt.Sprintf(`🔥 QueryBurn Alert

🚨 Expensive ClickHouse query detected

Severity: %s
👤 User: %s
⏱ Duration: %s
📖 Read: %s
🧠 Memory: %s
📦 Result rows: %d

💸 Why it matters:
%s

🔎 Fingerprint:
%s

🧾 Query:
%s`,
		f.Severity,
		valueOr(row.User, "unknown"),
		durationMS(row.QueryDurationMS),
		formatBytes(row.ReadBytes),
		formatBytes(row.MemoryUsage),
		row.ResultRows,
		strings.Join(f.Reasons, ", "),
		valueOr(row.NormalizedQueryHash, "n/a"),
		truncate(oneLine(row.Query), 700),
	)
}

func durationMS(ms int64) string {
	if ms < 1000 {
		return fmt.Sprintf("%dms", ms)
	}
	return fmt.Sprintf("%.1fs", float64(ms)/1000)
}

func formatBytes(value int64) string {
	const unit = 1000
	if value < unit {
		return fmt.Sprintf("%dB", value)
	}
	div, exp := int64(unit), 0
	for n := value / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f%cB", float64(value)/float64(div), "kMGTPE"[exp])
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

func valueOr(value, fallback string) string {
	if strings.TrimSpace(value) == "" {
		return fallback
	}
	return value
}
