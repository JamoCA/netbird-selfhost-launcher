package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeFakeExe(t *testing.T, dir, name string) string {
	t.Helper()
	p := filepath.Join(dir, name)
	if err := os.WriteFile(p, []byte("fake"), 0644); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestLoadConfigExisting(t *testing.T) {
	dir := t.TempDir()
	nb := writeFakeExe(t, dir, "netbird.exe")
	box := writeFakeExe(t, dir, "box.exe")
	body := `{"netbirdPath": ` + jsonQuote(nb) + `, "commandboxPath": ` + jsonQuote(box) + `}`
	if err := os.WriteFile(filepath.Join(dir, configFileName), []byte(body), 0644); err != nil {
		t.Fatal(err)
	}
	cfg, created, err := loadConfig(dir)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if created {
		t.Error("created should be false for an existing file")
	}
	if cfg.NetbirdPath != nb || cfg.CommandBoxPath != box {
		t.Errorf("paths not loaded: %+v", cfg)
	}
}

func TestLoadConfigCreatesWhenMissing(t *testing.T) {
	dir := t.TempDir()
	_, created, _ := loadConfig(dir)
	if !created {
		t.Error("created should be true when config.json is missing")
	}
	if _, err := os.Stat(filepath.Join(dir, configFileName)); err != nil {
		t.Errorf("config.json was not written: %v", err)
	}
}

func TestLoadConfigCorrupt(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, configFileName), []byte("{oops"), 0644); err != nil {
		t.Fatal(err)
	}
	_, _, err := loadConfig(dir)
	if err == nil {
		t.Fatal("expected an error for corrupt JSON")
	}
	if !strings.Contains(err.Error(), configFileName) {
		t.Errorf("error should name the file: %v", err)
	}
}

func TestLoadConfigBadPath(t *testing.T) {
	dir := t.TempDir()
	box := writeFakeExe(t, dir, "box.exe")
	missing := filepath.Join(dir, "no-such-netbird.exe")
	body := `{"netbirdPath": ` + jsonQuote(missing) + `, "commandboxPath": ` + jsonQuote(box) + `}`
	if err := os.WriteFile(filepath.Join(dir, configFileName), []byte(body), 0644); err != nil {
		t.Fatal(err)
	}
	_, _, err := loadConfig(dir)
	if err == nil {
		t.Fatal("expected an error for a nonexistent netbirdPath")
	}
	if !strings.Contains(err.Error(), missing) {
		t.Errorf("error should name the bad path: %v", err)
	}
}

func jsonQuote(s string) string {
	return `"` + strings.ReplaceAll(s, `\`, `\\`) + `"`
}
