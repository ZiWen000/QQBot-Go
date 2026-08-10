package config

import (
	"path/filepath"
	"testing"

	"github.com/zeromicro/go-zero/core/conf"
)

func TestProjectConfigCanBeLoaded(t *testing.T) {
	configPath := filepath.Join("..", "..", "etc", "qqbot-api.yaml")
	var projectConfig Config
	if err := conf.Load(configPath, &projectConfig); err != nil {
		t.Fatalf("load project config: %v", err)
	}

	if projectConfig.Bot.DefaultReplyMode != "off" {
		t.Fatalf("unexpected default reply mode %q", projectConfig.Bot.DefaultReplyMode)
	}
	if projectConfig.AI.BaseURL == "" || projectConfig.AI.Model == "" {
		t.Fatal("expected AI base URL and model in project config")
	}
}
