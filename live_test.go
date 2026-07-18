package main

import (
	"os"
	"strconv"
	"testing"
	"time"
)

// TestLiveExposeCycle exercises launch -> detect -> kill against the real
// netbird client. It opens a short-lived console window and creates a
// password-protected tunnel to an unused port. Set NETBIRD_LIVE=1 to run.
func TestLiveExposeCycle(t *testing.T) {
	if os.Getenv("NETBIRD_LIVE") != "1" {
		t.Skip("set NETBIRD_LIVE=1 to run the live expose cycle")
	}
	cfg, _, err := loadConfig(configDir())
	if err != nil {
		t.Fatal(err)
	}
	pid, err := launchExpose(cfg.NetbirdPath, []string{"expose", "--with-password", "live-test", "59999"})
	if err != nil {
		t.Fatalf("launch failed: %v", err)
	}
	t.Logf("launched PID %d", pid)
	time.Sleep(2 * time.Second)

	sessions, err := findExposeSessions()
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, s := range sessions {
		if s.PID == int32(pid) {
			found = true
			t.Logf("detected: PID %d %s", s.PID, s.Cmdline)
		}
	}
	if !found {
		_ = killSession(int32(pid))
		t.Fatalf("PID %d not detected among %d expose sessions (did the process exit early?)", pid, len(sessions))
	}

	// NETBIRD_LIVE_HOLD keeps the session up for N seconds so the console
	// window can be inspected manually before the test kills it.
	if hold := os.Getenv("NETBIRD_LIVE_HOLD"); hold != "" {
		if n, convErr := strconv.Atoi(hold); convErr == nil {
			t.Logf("holding session for %d seconds", n)
			time.Sleep(time.Duration(n) * time.Second)
		}
	}

	if err := killSession(int32(pid)); err != nil {
		t.Fatalf("kill failed: %v", err)
	}
	time.Sleep(1 * time.Second)
	sessions, _ = findExposeSessions()
	for _, s := range sessions {
		if s.PID == int32(pid) {
			t.Fatalf("PID %d still running after kill", pid)
		}
	}
}
