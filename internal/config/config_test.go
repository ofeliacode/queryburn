package config

import "testing"

func TestValidateRequiresClickHouseDSN(t *testing.T) {
	cfg := Config{}
	if err := cfg.Validate(); err == nil {
		t.Fatal("expected validation error")
	}
}

func TestValidateRequiresTelegramFieldsWhenEnabled(t *testing.T) {
	cfg := Config{ClickHouseDSN: "http://localhost:8123", TelegramEnabled: true}
	if err := cfg.Validate(); err == nil {
		t.Fatal("expected validation error")
	}

	cfg.TelegramBotToken = "token"
	cfg.TelegramChatID = "chat"
	if err := cfg.Validate(); err != nil {
		t.Fatal(err)
	}
}
