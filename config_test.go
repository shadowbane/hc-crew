package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeConfig(t *testing.T, body string) {
	t.Helper()
	d := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", d)
	if err := os.MkdirAll(filepath.Join(d, "hc-crew"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(configPath(), []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestLoadConfig(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	if c, err := loadConfig(); err != nil || c != defaultConfig() {
		t.Errorf("no file: %+v, %v", c, err)
	}

	writeConfig(t, `{"main":{"effort":"max"},"checker":{"model":"claude-sonnet-9"}}`)
	want := defaultConfig()
	want.Main.Effort, want.Checker.Model = "max", "claude-sonnet-9"
	if c, err := loadConfig(); err != nil || c != want {
		t.Errorf("partial file: %+v, %v", c, err)
	}

	for body, msg := range map[string]string{
		`{"main":`:                              "config.json",
		`{"chekcer":{"model":"sonnet"}}`:        "chekcer",
		`{"main":{"effort":"huge"}}`:            "huge",
		`{"advisor":{"model":""}}`:              "empty",
		`{"checker":{"model":"claude-opus-5"}}`: "Sonnet",
		`{"swarm":{"model":"sonnet"}}`:          "Haiku",
	} {
		writeConfig(t, body)
		if _, err := loadConfig(); err == nil || !strings.Contains(err.Error(), msg) {
			t.Errorf("%s: got %v, want an error with %q", body, err, msg)
		}
	}
}

func TestSettingsAliasEnv(t *testing.T) {
	t.Setenv("HC_CREW_STATE", t.TempDir())
	read := func(m *Meta) map[string]string {
		t.Helper()
		if err := saveMeta(m); err != nil {
			t.Fatal(err)
		}
		p, err := writeSettings(m, "hc-crew")
		if err != nil {
			t.Fatal(err)
		}
		b, _ := os.ReadFile(p)
		var s struct {
			Env map[string]string `json:"env"`
		}
		if err := json.Unmarshal(b, &s); err != nil {
			t.Fatal(err)
		}
		return s.Env
	}
	env := read(&Meta{ID: "a", CheckerModel: "claude-sonnet-5-6", SwarmModel: "claude-haiku-5-5"})
	if env["ANTHROPIC_DEFAULT_SONNET_MODEL"] != "claude-sonnet-5-6" || env["ANTHROPIC_DEFAULT_HAIKU_MODEL"] != "claude-haiku-5-5" {
		t.Errorf("full ids: %v", env)
	}
	if env := read(&Meta{ID: "b", CheckerModel: "sonnet"}); len(env) != 0 {
		t.Errorf("alias or old crew must set nothing: %v", env)
	}
}
