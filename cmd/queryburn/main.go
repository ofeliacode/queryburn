package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/ofeliacode/queryburn/internal/alerts"
	"github.com/ofeliacode/queryburn/internal/analyzer"
	"github.com/ofeliacode/queryburn/internal/clickhouse"
	"github.com/ofeliacode/queryburn/internal/config"
	"github.com/ofeliacode/queryburn/internal/state"
)

func main() {
	log.SetFlags(0)

	if len(os.Args) < 2 {
		usage()
		os.Exit(2)
	}

	switch os.Args[1] {
	case "scan":
		runScan(os.Args[2:])
	case "watch":
		runWatch(os.Args[2:])
	default:
		usage()
		os.Exit(2)
	}
}

func runScan(args []string) {
	cfg := parseConfig("scan", args)
	ctx, cancel := context.WithTimeout(context.Background(), cfg.QueryTimeout)
	defer cancel()

	if err := scanOnce(ctx, cfg); err != nil {
		log.Fatal(err)
	}
}

func runWatch(args []string) {
	cfg := parseConfig("watch", args)
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	ticker := time.NewTicker(cfg.ScanInterval)
	defer ticker.Stop()

	for {
		runCtx, cancel := context.WithTimeout(ctx, cfg.QueryTimeout)
		if err := scanOnce(runCtx, cfg); err != nil {
			log.Printf("scan failed: %v", err)
		}
		cancel()

		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

func parseConfig(command string, args []string) config.Config {
	fs := flag.NewFlagSet(command, flag.ExitOnError)
	cfg := config.FromEnv()

	fs.StringVar(&cfg.ClickHouseDSN, "clickhouse-dsn", cfg.ClickHouseDSN, "ClickHouse HTTP DSN, e.g. http://user:pass@localhost:8123/default")
	fs.StringVar(&cfg.TelegramBotToken, "telegram-bot-token", cfg.TelegramBotToken, "Telegram bot token")
	fs.StringVar(&cfg.TelegramChatID, "telegram-chat-id", cfg.TelegramChatID, "Telegram chat or channel id")
	fs.DurationVar(&cfg.ScanWindow, "window", cfg.ScanWindow, "query_log lookback window")
	fs.DurationVar(&cfg.ScanInterval, "interval", cfg.ScanInterval, "watch scan interval")
	fs.DurationVar(&cfg.QueryTimeout, "timeout", cfg.QueryTimeout, "ClickHouse query timeout")
	fs.Int64Var(&cfg.MinDurationMS, "min-duration-ms", cfg.MinDurationMS, "alert threshold for query duration")
	fs.Int64Var(&cfg.MinReadBytes, "min-read-bytes", cfg.MinReadBytes, "alert threshold for read bytes")
	fs.Int64Var(&cfg.MinMemoryBytes, "min-memory-bytes", cfg.MinMemoryBytes, "alert threshold for memory usage")
	fs.StringVar(&cfg.StatePath, "state", cfg.StatePath, "path to local dedupe state")
	fs.BoolVar(&cfg.TelegramEnabled, "telegram", cfg.TelegramEnabled, "send Telegram alerts")

	_ = fs.Parse(args)
	if err := cfg.Validate(); err != nil {
		log.Fatal(err)
	}
	return cfg
}

func scanOnce(ctx context.Context, cfg config.Config) error {
	client, err := clickhouse.NewHTTPClient(cfg.ClickHouseDSN)
	if err != nil {
		return err
	}

	queries, err := client.ExpensiveQueries(ctx, clickhouse.QueryOptions{
		Window:         cfg.ScanWindow,
		MinDurationMS:  cfg.MinDurationMS,
		MinReadBytes:   cfg.MinReadBytes,
		MinMemoryBytes: cfg.MinMemoryBytes,
		Limit:          20,
	})
	if err != nil {
		return err
	}

	findings := analyzer.Analyze(queries)
	if len(findings) == 0 {
		fmt.Printf("No expensive queries found in the last %s.\n", cfg.ScanWindow)
		return nil
	}

	fmt.Print(analyzer.FormatConsole(findings, cfg.ScanWindow))

	if !cfg.TelegramEnabled {
		return nil
	}

	st, err := state.Load(cfg.StatePath)
	if err != nil {
		return err
	}

	sender := alerts.NewTelegram(cfg.TelegramBotToken, cfg.TelegramChatID)
	for _, finding := range findings {
		if st.SeenRecently(finding.DedupeKey(), cfg.DedupeTTL) {
			continue
		}
		if err := sender.Send(ctx, alerts.FormatTelegram(finding)); err != nil {
			return err
		}
		st.Mark(finding.DedupeKey(), time.Now())
	}

	return st.Save(cfg.StatePath)
}

func usage() {
	fmt.Println(`QueryBurn - Telegram alerts for expensive ClickHouse queries.

Usage:
  queryburn scan  [flags]
  queryburn watch [flags]

Required:
  CLICKHOUSE_DSN or --clickhouse-dsn

Telegram:
  TELEGRAM_BOT_TOKEN and TELEGRAM_CHAT_ID, plus --telegram or TELEGRAM_ENABLED=true`)
}
