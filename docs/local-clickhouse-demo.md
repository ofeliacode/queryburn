# Local ClickHouse demo

Use this guide to test QueryBurn against a real local ClickHouse server and send real Telegram alerts.

This demo uses Docker Desktop and the official ClickHouse server image.

## 1. Start ClickHouse

```powershell
$env:PATH = "C:\Program Files\Docker\Docker\resources\bin;" + $env:PATH

docker run -d `
  --name queryburn-clickhouse `
  -p 8123:8123 `
  -p 9000:9000 `
  clickhouse/clickhouse-server:latest
```

Check that ClickHouse is ready:

```powershell
Invoke-RestMethod http://127.0.0.1:8123/ping
```

Expected output:

```text
Ok.
```

If the container already exists, start it:

```powershell
docker start queryburn-clickhouse
```

## 2. Create a read-only user

The default Docker image disables network access for the `default` user unless a password is configured. For the demo, create a dedicated read-only user:

```powershell
docker exec queryburn-clickhouse clickhouse-client --query "CREATE USER IF NOT EXISTS queryburn IDENTIFIED BY 'queryburn'"
docker exec queryburn-clickhouse clickhouse-client --query "GRANT SELECT ON system.query_log TO queryburn"
docker exec queryburn-clickhouse clickhouse-client --query "SHOW GRANTS FOR queryburn"
```

## 3. Generate sample workload

Run a couple of queries that scan enough data for a local demo:

```powershell
docker exec queryburn-clickhouse clickhouse-client --query "SELECT count() FROM numbers(20000000)"

docker exec queryburn-clickhouse clickhouse-client --query "SELECT number % 100 AS bucket, count() FROM numbers(15000000) GROUP BY bucket ORDER BY count() DESC"

docker exec queryburn-clickhouse clickhouse-client --query "SYSTEM FLUSH LOGS"
```

## 4. Scan ClickHouse

These thresholds are intentionally low for the local demo. Production thresholds should usually be much higher.

```powershell
go run ./cmd/queryburn scan `
  --clickhouse-dsn "http://queryburn:queryburn@127.0.0.1:8123/default" `
  --window 5m `
  --min-duration-ms 30000 `
  --min-read-bytes 10000000 `
  --min-memory-bytes 1000000000
```

Expected output:

```text
Expensive ClickHouse queries in the last 5m0s

1. severity=critical user=default duration=41ms read=160.0MB result_rows=1
   reason: huge scan for a small result, read more than 10.0MB
   query: SELECT count() FROM numbers(20000000)

2. severity=critical user=default duration=67ms read=120.0MB result_rows=100
   reason: huge scan for a small result, read more than 10.0MB
   query: SELECT number % 100 AS bucket, count() FROM numbers(15000000) GROUP BY bucket ORDER BY count() DESC
```

## 5. Send real Telegram alerts

First set your Telegram bot token and chat ID. See [Telegram setup](telegram.md) if you need help finding them.

```powershell
$env:TELEGRAM_BOT_TOKEN="123456:token"
$env:TELEGRAM_CHAT_ID="123456789"
```

Then scan and send alerts:

```powershell
go run ./cmd/queryburn scan `
  --clickhouse-dsn "http://queryburn:queryburn@127.0.0.1:8123/default" `
  --window 5m `
  --min-duration-ms 30000 `
  --min-read-bytes 10000000 `
  --min-memory-bytes 1000000000 `
  --telegram `
  --telegram-bot-token $env:TELEGRAM_BOT_TOKEN `
  --telegram-chat-id $env:TELEGRAM_CHAT_ID `
  --state ".queryburn/local-demo.json"
```

Expected ending:

```text
Telegram alerts sent: 2
```

## Cleanup

Stop the demo container:

```powershell
docker stop queryburn-clickhouse
```

Remove it completely:

```powershell
docker rm queryburn-clickhouse
```
