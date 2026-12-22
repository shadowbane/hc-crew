package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
)

// roleConfig is the model of one crew role. Only main has an effort.
type roleConfig struct {
	Model string `json:"model"`
}

// Config is the user's config.json. Anything the file leaves out keeps its
// built-in default, and flags win over both.
type Config struct {
	Main struct {
		Model  string `json:"model"`
		Effort string `json:"effort"`
	} `json:"main"`
	Advisor roleConfig `json:"advisor"`
	Checker roleConfig `json:"checker"`
	Swarm   roleConfig `json:"swarm"`
}

func defaultConfig() Config {
	var c Config
	c.Main.Model, c.Main.Effort = "claude-opus-5-6", "high"
	c.Advisor.Model = "claude-fable-5-2"
	c.Checker.Model = "claude-sonnet-5-6"
	c.Swarm.Model = "claude-haiku-5-5"
	return c
}

func configPath() string {
	if d := os.Getenv("XDG_CONFIG_HOME"); d != "" {
		return filepath.Join(d, "hc-crew", "config.json")
	}
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".config", "hc-crew", "config.json")
}

// loadConfig reads config.json over the defaults. A missing file is fine; a
// broken one is an error, so a typo can't silently run the wrong model.
func loadConfig() (Config, error) {
	c := defaultConfig()
	p := configPath()
	f, err := os.Open(p)
	if errors.Is(err, fs.ErrNotExist) {
		return c, nil
	}
	if err != nil {
		return c, err
	}
	defer f.Close()
	dec := json.NewDecoder(f)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&c); err != nil {
		return c, fmt.Errorf("%s: %w", p, err)
	}
	if c.Main.Model == "" || c.Advisor.Model == "" {
		return c, fmt.Errorf("%s: model can't be empty", p)
	}
	if err := checkEffort(c.Main.Effort); err != nil {
		return c, fmt.Errorf("%s: %w", p, err)
	}
	// Main starts these two by the alias "sonnet" or "haiku", which is also how
	// the dashboard tells them apart, so only the version can be chosen.
	if !isFamily(c.Checker.Model, "sonnet") {
		return c, fmt.Errorf("%s: checker model %q: use a Sonnet model", p, c.Checker.Model)
	}
	if !isFamily(c.Swarm.Model, "haiku") {
		return c, fmt.Errorf("%s: swarm model %q: use a Haiku model", p, c.Swarm.Model)
	}
	return c, nil
}

// aliasEnv sets which versions the subagent aliases mean in main's session.
// Claude's Agent tool takes only an alias, not a full model id. A bare alias,
// or "" from a crew saved before 0.3.0, leaves the choice to Claude Code.
func aliasEnv(m *Meta) map[string]string {
	env := map[string]string{}
	if m.CheckerModel != "" && m.CheckerModel != "sonnet" {
		env["ANTHROPIC_DEFAULT_SONNET_MODEL"] = m.CheckerModel
	}
	if m.SwarmModel != "" && m.SwarmModel != "haiku" {
		env["ANTHROPIC_DEFAULT_HAIKU_MODEL"] = m.SwarmModel
	}
	return env
}
