package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
)

// configDir returns where config.json lives: next to the built executable,
// or the working directory under `go run` (whose exe is a temp build).
func configDir() string {
	exe, err := os.Executable()
	if err != nil || strings.Contains(exe, "go-build") {
		wd, _ := os.Getwd()
		return wd
	}
	return filepath.Dir(exe)
}

func main() {
	check := flag.Bool("check", false, "print config, expose sessions, and running servers, then exit")
	flag.Parse()

	dir := configDir()
	cfg, created, err := loadConfig(dir)
	note := ""
	if created {
		note = "Created " + filepath.Join(dir, configFileName) + " with detected defaults."
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "Config error:", err)
		if created {
			fmt.Fprintln(os.Stderr, note, "Edit it and run again.")
		}
		os.Exit(1)
	}

	if *check {
		os.Exit(runCheck(cfg, note))
	}

	sessions, sErr := findExposeSessions()
	if sErr != nil {
		fmt.Fprintln(os.Stderr, "Could not scan for expose sessions:", sErr)
	}
	p := tea.NewProgram(newModel(cfg, note, sessions), tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		fmt.Fprintln(os.Stderr, "Error:", err)
		os.Exit(1)
	}
}

// runCheck is the non-interactive diagnostic used for verification.
func runCheck(cfg Config, note string) int {
	fmt.Println("netbird-launcher --check")
	fmt.Println("  netbirdPath:    ", cfg.NetbirdPath)
	fmt.Println("  commandboxPath: ", cfg.CommandBoxPath)
	if note != "" {
		fmt.Println(" ", note)
	}

	fmt.Println("\nActive netbird expose sessions:")
	sessions, err := findExposeSessions()
	if err != nil {
		fmt.Println("  error:", err)
		return 1
	}
	if len(sessions) == 0 {
		fmt.Println("  (none)")
	}
	for _, s := range sessions {
		fmt.Printf("  PID %-7d %s\n", s.PID, s.Cmdline)
	}

	fmt.Println("\nRunning CommandBox servers:")
	servers, err := fetchServers(cfg.CommandBoxPath)
	if err != nil {
		fmt.Println("  error:", err)
		return 1
	}
	running := runningServers(servers)
	if len(running) == 0 {
		fmt.Println("  (none)")
	}
	for _, s := range running {
		fmt.Printf("  %-28s %-16s %s:%d\n", s.Name, s.EngineLabel(), s.Host, int(s.Port))
	}
	return 0
}
