package main

import "testing"

func TestIsExposeCmdline(t *testing.T) {
	cases := []struct {
		name     string
		procName string
		cmdline  string
		want     bool
	}{
		{"plain expose", "netbird.exe", `netbird.exe expose 8080`, true},
		{"quoted path with spaces", "netbird.exe", `"C:\Program Files\Netbird\netbird.exe" expose --protocol http --with-password cf-word 8842`, true},
		{"uppercase process name", "NETBIRD.EXE", `netbird expose 8080`, true},
		{"no exe suffix", "netbird", `netbird expose 8080`, true},
		{"netbird but not expose", "netbird.exe", `"C:\Program Files\Netbird\netbird.exe" status`, false},
		{"other process", "notepad.exe", `notepad.exe expose 8080`, false},
		{"expose inside another token", "netbird.exe", `netbird.exe up --hostname=exposetest`, false},
		{"expose in path only", "netbird.exe", `C:\tools\expose\netbird.exe status`, false},
		{"empty cmdline", "netbird.exe", ``, false},
	}
	for _, c := range cases {
		if got := isExposeCmdline(c.procName, c.cmdline); got != c.want {
			t.Errorf("%s: isExposeCmdline(%q, %q) = %v, want %v", c.name, c.procName, c.cmdline, got, c.want)
		}
	}
}
