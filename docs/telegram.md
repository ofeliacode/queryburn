# Telegram setup

Use this guide to send a QueryBurn test alert to your own Telegram chat.

## 1. Create a bot

1. Open Telegram.
2. Search for `@BotFather`.
3. Send `/newbot`.
4. Follow the prompts.
5. Copy the bot token.

The token looks like this:

```text
1234567890:ABCdefGhIJKlmNoPQRsTUV
```

Keep this token private.

## 2. Start the bot

Open your new bot and send:

```text
/start
```

Telegram will not return your chat ID until you send at least one message to the bot.

## 3. Get your chat ID

In PowerShell:

```powershell
$env:TELEGRAM_BOT_TOKEN="1234567890:ABCdefGhIJKlmNoPQRsTUV"
$r = Invoke-RestMethod "https://api.telegram.org/bot$env:TELEGRAM_BOT_TOKEN/getUpdates"
$r.result[0].message.chat.id
```

Save the returned ID:

```powershell
$env:TELEGRAM_CHAT_ID="123456789"
```

If `result` is empty, send `/start` to the bot and run `getUpdates` again.

## 4. Send a mock QueryBurn alert

From the repository root:

```powershell
go run ./cmd/queryburn mock-alert `
  --mock-file examples/mock-query.json `
  --telegram `
  --telegram-bot-token $env:TELEGRAM_BOT_TOKEN `
  --telegram-chat-id $env:TELEGRAM_CHAT_ID
```

You should receive a Telegram alert with the same format used by QueryBurn in production.

## Telegram channels

To send alerts to a channel:

1. Add your bot to the channel.
2. Make it an admin.
3. Use the channel chat ID, usually starting with `-100`.

For private channels, you may need to send a message in the channel first and then inspect `getUpdates`.
