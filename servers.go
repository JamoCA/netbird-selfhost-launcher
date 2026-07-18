package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os/exec"
	"strconv"
	"strings"
)

// flexInt unmarshals a JSON number or a numeric string; anything else
// becomes 0. CommandBox mixes both styles across fields and versions.
type flexInt int

func (f *flexInt) UnmarshalJSON(data []byte) error {
	s := strings.Trim(string(data), `"`)
	n, err := strconv.Atoi(s)
	if err != nil {
		*f = 0
		return nil
	}
	*f = flexInt(n)
	return nil
}

// Server is one entry from `box server list --json`, trimmed to the fields
// the launcher uses.
type Server struct {
	Name           string  `json:"name"`
	Status         string  `json:"status"`
	Host           string  `json:"host"`
	Port           flexInt `json:"port"`
	CFEngine       string  `json:"cfengine"`
	EngineName     string  `json:"engineName"`
	EngineVersion  string  `json:"engineVersion"`
	Webroot        string  `json:"webroot"`
	OpenBrowserURL string  `json:"openBrowserURL"`
}

// EngineLabel returns a short engine description like "adobe@2016".
func (s Server) EngineLabel() string {
	if s.CFEngine != "" {
		return s.CFEngine
	}
	if s.EngineName != "" {
		if s.EngineVersion != "" {
			return s.EngineName + "@" + s.EngineVersion
		}
		return s.EngineName
	}
	return "unknown"
}

// parseServerList decodes the JSON array printed by `box server list --json`,
// ignoring any banner noise before the first bracket.
func parseServerList(data []byte) ([]Server, error) {
	start := bytes.IndexByte(data, '[')
	if start < 0 {
		return nil, fmt.Errorf("no JSON array found in box output")
	}
	var servers []Server
	if err := json.Unmarshal(data[start:], &servers); err != nil {
		return nil, fmt.Errorf("cannot parse box server list: %w", err)
	}
	return servers, nil
}

// runningServers filters the list down to servers whose status is "running".
func runningServers(in []Server) []Server {
	var out []Server
	for _, s := range in {
		if strings.EqualFold(s.Status, "running") {
			out = append(out, s)
		}
	}
	return out
}

// fetchServers runs `box server list --json` and parses the result.
func fetchServers(boxPath string) ([]Server, error) {
	cmd := exec.Command(boxPath, "server", "list", "--json")
	out, err := cmd.Output()
	if err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok && len(exitErr.Stderr) > 0 {
			return nil, fmt.Errorf("box server list failed: %s", strings.TrimSpace(string(exitErr.Stderr)))
		}
		return nil, fmt.Errorf("box server list failed: %w", err)
	}
	return parseServerList(out)
}
