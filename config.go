package main

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
)

const configFileName = "config.json"

var (
	defaultNetbirdPath    = `C:\Program Files\Netbird\netbird.exe`
	defaultCommandBoxPath = `C:\commandbox\box.exe`
)

// Config holds the paths to the two external tools the launcher drives.
type Config struct {
	NetbirdPath    string `json:"netbirdPath"`
	CommandBoxPath string `json:"commandboxPath"`
}

// detectDefaults finds netbird and box at their usual install locations,
// falling back to PATH lookup. Missing tools leave an empty path, which
// validate reports.
func detectDefaults() Config {
	var cfg Config
	if _, err := os.Stat(defaultNetbirdPath); err == nil {
		cfg.NetbirdPath = defaultNetbirdPath
	} else if p, lookErr := exec.LookPath("netbird"); lookErr == nil {
		cfg.NetbirdPath = p
	}
	if _, err := os.Stat(defaultCommandBoxPath); err == nil {
		cfg.CommandBoxPath = defaultCommandBoxPath
	} else if p, lookErr := exec.LookPath("box"); lookErr == nil {
		cfg.CommandBoxPath = p
	}
	return cfg
}

// loadConfig reads config.json from dir. When the file is missing it writes
// one with detected defaults and reports created=true. A returned error
// always names the file or path at fault.
func loadConfig(dir string) (cfg Config, created bool, err error) {
	path := filepath.Join(dir, configFileName)
	data, readErr := os.ReadFile(path)
	if os.IsNotExist(readErr) {
		cfg = detectDefaults()
		out, mErr := json.MarshalIndent(cfg, "", "\t")
		if mErr != nil {
			return Config{}, false, mErr
		}
		if wErr := os.WriteFile(path, append(out, '\n'), 0644); wErr != nil {
			return Config{}, false, fmt.Errorf("cannot create %s: %w", path, wErr)
		}
		return cfg, true, cfg.validate()
	}
	if readErr != nil {
		return Config{}, false, readErr
	}
	if uErr := json.Unmarshal(data, &cfg); uErr != nil {
		return Config{}, false, fmt.Errorf("cannot parse %s: %w", path, uErr)
	}
	return cfg, false, cfg.validate()
}

func (c Config) validate() error {
	if c.NetbirdPath == "" {
		return fmt.Errorf("netbirdPath is not set in %s", configFileName)
	}
	if _, err := os.Stat(c.NetbirdPath); err != nil {
		return fmt.Errorf("netbirdPath does not exist: %s", c.NetbirdPath)
	}
	if c.CommandBoxPath == "" {
		return fmt.Errorf("commandboxPath is not set in %s", configFileName)
	}
	if _, err := os.Stat(c.CommandBoxPath); err != nil {
		return fmt.Errorf("commandboxPath does not exist: %s", c.CommandBoxPath)
	}
	return nil
}
