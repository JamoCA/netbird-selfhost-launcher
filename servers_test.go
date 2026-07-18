package main

import "testing"

const serverListFixture = `[
	{"name":"cf-word","status":"running","port":8842,"host":"0.0.0.0","cfengine":"adobe@2016","engineName":"adobe","engineVersion":"2016.0.17+325979","webroot":"C:\\sites\\cf-word","openBrowserURL":"http://127.0.0.1:8842"},
	{"name":"cloudns","status":"RUNNING","port":"8912","host":"0.0.0.0","cfengine":"adobe@2016"},
	{"name":"cf2025","status":"stopped","port":2025,"host":"127.0.0.1","cfengine":"adobe@2025"}
]`

func TestParseServerList(t *testing.T) {
	servers, err := parseServerList([]byte(serverListFixture))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(servers) != 3 {
		t.Fatalf("expected 3 servers, got %d", len(servers))
	}
	if servers[0].Name != "cf-word" || int(servers[0].Port) != 8842 {
		t.Errorf("first server wrong: %+v", servers[0])
	}
	if int(servers[1].Port) != 8912 {
		t.Errorf("string port not parsed: %+v", servers[1])
	}
	if servers[0].EngineLabel() != "adobe@2016" {
		t.Errorf("engine label wrong: %s", servers[0].EngineLabel())
	}
}

func TestParseServerListWithBanner(t *testing.T) {
	noisy := "Some banner text\r\n" + serverListFixture
	servers, err := parseServerList([]byte(noisy))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(servers) != 3 {
		t.Errorf("expected 3 servers, got %d", len(servers))
	}
}

func TestParseServerListInvalid(t *testing.T) {
	if _, err := parseServerList([]byte("not json at all")); err == nil {
		t.Error("expected an error for non-JSON input")
	}
	if _, err := parseServerList([]byte("[{broken")); err == nil {
		t.Error("expected an error for truncated JSON")
	}
}

func TestParseServerListEmpty(t *testing.T) {
	servers, err := parseServerList([]byte("[]"))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(servers) != 0 {
		t.Errorf("expected empty list, got %d", len(servers))
	}
}

func TestRunningServers(t *testing.T) {
	servers, _ := parseServerList([]byte(serverListFixture))
	running := runningServers(servers)
	if len(running) != 2 {
		t.Fatalf("expected 2 running servers, got %d", len(running))
	}
	if running[0].Name != "cf-word" || running[1].Name != "cloudns" {
		t.Errorf("wrong servers: %+v", running)
	}
}
