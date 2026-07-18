package main

import (
	"strings"

	"github.com/shirou/gopsutil/v4/process"
)

// ExposeSession is a running `netbird expose` process on this machine.
type ExposeSession struct {
	PID     int32
	Cmdline string
}

// isExposeCmdline reports whether a process is a netbird expose session:
// the process is netbird and its command line carries the standalone
// `expose` subcommand token.
func isExposeCmdline(procName, cmdline string) bool {
	if !strings.EqualFold(procName, "netbird.exe") && !strings.EqualFold(procName, "netbird") {
		return false
	}
	// Strip quotes so a quoted exe path splits harmlessly; path fragments
	// never equal the bare token "expose".
	for _, field := range strings.Fields(strings.ReplaceAll(cmdline, `"`, " ")) {
		if strings.EqualFold(field, "expose") {
			return true
		}
	}
	return false
}

// findExposeSessions scans the process table for netbird expose sessions.
func findExposeSessions() ([]ExposeSession, error) {
	procs, err := process.Processes()
	if err != nil {
		return nil, err
	}
	var sessions []ExposeSession
	for _, p := range procs {
		name, nErr := p.Name()
		if nErr != nil || (!strings.EqualFold(name, "netbird.exe") && !strings.EqualFold(name, "netbird")) {
			continue
		}
		cmdline, cErr := p.Cmdline()
		if cErr != nil {
			continue
		}
		if isExposeCmdline(name, cmdline) {
			sessions = append(sessions, ExposeSession{PID: p.Pid, Cmdline: cmdline})
		}
	}
	return sessions, nil
}

// killSession terminates the process behind an expose session. NetBird's
// management server drops the public endpoint after its 90 second TTL.
func killSession(pid int32) error {
	p, err := process.NewProcess(pid)
	if err != nil {
		return err
	}
	return p.Kill()
}
