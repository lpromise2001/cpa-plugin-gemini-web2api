package cpa

import (
	"testing"
	"time"

	"github.com/Mag1cFall/Gemini-Web2API/internal/config"
)

func TestParsePluginConfigUpstreamOptions(t *testing.T) {
	raw := []byte(`first_event_timeout: "30"
task_thinking: true
max_account_switches: "4"
max_quota_switches: "2"
account_switch_interval: "3"`)
	_, cfg, _, err := ParsePluginConfig(raw)
	if err != nil {
		t.Fatalf("ParsePluginConfig failed: %v", err)
	}
	if cfg.FirstEventTimeout != "30" || !cfg.TaskThinking || cfg.MaxAccountSwitches != 4 || cfg.MaxQuotaSwitches != "2" || cfg.AccountSwitchInterval != "3" {
		t.Fatalf("unexpected parsed options: timeout=%q task=%v accountSwitches=%d quotaSwitches=%q interval=%q",
			cfg.FirstEventTimeout, cfg.TaskThinking, cfg.MaxAccountSwitches, cfg.MaxQuotaSwitches, cfg.AccountSwitchInterval)
	}
	if got := config.ParseOptionalSeconds(cfg.FirstEventTimeout); got != 30*time.Second {
		t.Fatalf("unexpected first event timeout duration: %v", got)
	}
}

func TestParsePluginConfigUpstreamOptionDefaultsAndFallbacks(t *testing.T) {
	raw := []byte(`first_event_timeout: "bad"
max_account_switches: "-1"
max_quota_switches: "bad"
account_switch_interval: "off"`)
	_, cfg, _, err := ParsePluginConfig(raw)
	if err != nil {
		t.Fatalf("ParsePluginConfig failed: %v", err)
	}
	if cfg.FirstEventTimeout != "off" || cfg.TaskThinking || cfg.MaxAccountSwitches != -1 || cfg.MaxQuotaSwitches != "off" || cfg.AccountSwitchInterval != "off" {
		t.Fatalf("unexpected fallback options: timeout=%q task=%v accountSwitches=%d quotaSwitches=%q interval=%q",
			cfg.FirstEventTimeout, cfg.TaskThinking, cfg.MaxAccountSwitches, cfg.MaxQuotaSwitches, cfg.AccountSwitchInterval)
	}
}
