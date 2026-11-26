package main

import (
	"encoding/json"
	"os"
	"path/filepath"
)

const (
	AppName    = "HeadsetSwitchHook"
	AppVersion = "0.1"
	AppRepo    = "https://github.com/yonggary-1/HeadsetSwitchHook"
)

const (
	ActNone  = "none"
	ActRun   = "run"
	ActMacro = "macro"
)

type Action struct {
	Type   string `json:"type"`
	Target string `json:"target"`
}

type ButtonCfg struct {
	Name       string    `json:"name"`
	VID        int       `json:"vid"`
	PID        int       `json:"pid"`
	UsagePage  int       `json:"usagePage"`
	Usage      int       `json:"usage"`
	Product    string    `json:"product"`
	DevicePath string    `json:"devicePath"`
	Kind       string    `json:"kind"`
	Pattern    string    `json:"pattern"`
	Mask       string    `json:"mask"`
	State      string    `json:"state,omitempty"`
	Actions    [3]Action `json:"actions"` // 0=1회, 1=2회, 2=길게
}

type Settings struct {
	LongMs      int  `json:"longMs"`
	DoubleMs    int  `json:"doubleMs"`
	StartToTray bool `json:"startToTray"`
	CloseToTray bool `json:"closeToTray"`
	HideRepeats bool `json:"hideRepeats"`
}

type Config struct {
	Version  string       `json:"version"`
	Settings Settings     `json:"settings"`
	Buttons  []*ButtonCfg `json:"buttons"`
}

func defaultConfig() *Config {
	return &Config{
		Version:  AppVersion,
		Settings: Settings{LongMs: 600, DoubleMs: 350, StartToTray: false, CloseToTray: true, HideRepeats: true},
	}
}

func exeDir() string {
	p, err := os.Executable()
	if err != nil {
		return "."
	}
	return filepath.Dir(p)
}

func configPath() string { return filepath.Join(exeDir(), "headsetswitchhook.json") }

func clampMs(v, def int) int {
	if v < 100 || v > 5000 {
		return def
	}
	return v
}

func loadConfig() (*Config, error) {
	c := defaultConfig()
	b, err := os.ReadFile(configPath())
	if err != nil {
		if os.IsNotExist(err) {
			return c, nil
		}
		return c, err
	}
	if err := json.Unmarshal(b, c); err != nil {
		return defaultConfig(), err
	}
	c.Settings.LongMs = clampMs(c.Settings.LongMs, 600)
	c.Settings.DoubleMs = clampMs(c.Settings.DoubleMs, 350)
	for _, bc := range c.Buttons {
		for i := range bc.Actions {
			if bc.Actions[i].Type == "" {
				bc.Actions[i].Type = ActNone
			}
		}
	}
	return c, nil
}

func saveConfig(c *Config) error {
	c.Version = AppVersion
	b, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return err
	}
	tmp := configPath() + ".tmp"
	if err := os.WriteFile(tmp, b, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, configPath())
}
