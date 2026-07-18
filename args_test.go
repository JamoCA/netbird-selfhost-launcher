package main

import (
	"reflect"
	"strings"
	"testing"
)

func TestBuildExposeArgsMinimal(t *testing.T) {
	got := buildExposeArgs(ExposeOptions{Port: "8842"})
	want := []string{"expose", "--protocol", "http", "8842"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestBuildExposeArgsPassword(t *testing.T) {
	got := buildExposeArgs(ExposeOptions{Port: "8842", UsePassword: true, Password: "cf-word"})
	want := []string{"expose", "--protocol", "http", "--with-password", "cf-word", "8842"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestBuildExposeArgsPasswordDisabled(t *testing.T) {
	got := buildExposeArgs(ExposeOptions{Port: "8842", UsePassword: false, Password: "cf-word"})
	for _, a := range got {
		if a == "--with-password" {
			t.Errorf("password flag present while toggle is off: %v", got)
		}
	}
}

func TestBuildExposeArgsEmptyPasswordOmitted(t *testing.T) {
	got := buildExposeArgs(ExposeOptions{Port: "8842", UsePassword: true, Password: "  "})
	for _, a := range got {
		if a == "--with-password" {
			t.Errorf("empty password should omit the flag: %v", got)
		}
	}
}

func TestBuildExposeArgsAllOptions(t *testing.T) {
	got := buildExposeArgs(ExposeOptions{
		Port:         "5432",
		Protocol:     "tcp",
		UsePassword:  true,
		Password:     "secret",
		PIN:          "123456",
		ExternalPort: "15432",
		CustomDomain: "db.example.com",
		NamePrefix:   "demo",
		UserGroups:   "devops,Backend",
	})
	want := []string{
		"expose", "--protocol", "tcp",
		"--with-password", "secret",
		"--with-pin", "123456",
		"--with-external-port", "15432",
		"--with-custom-domain", "db.example.com",
		"--with-name-prefix", "demo",
		"--with-user-groups", "devops,Backend",
		"5432",
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestBuildExposeArgsPortIsLast(t *testing.T) {
	got := buildExposeArgs(ExposeOptions{Port: "9999", NamePrefix: "x"})
	if got[len(got)-1] != "9999" {
		t.Errorf("port must be the final argument: %v", got)
	}
}

func TestCommandPreviewQuotesSpaces(t *testing.T) {
	p := commandPreview(`C:\Program Files\Netbird\netbird.exe`, []string{"expose", "8080"})
	if !strings.HasPrefix(p, `"C:\Program Files\Netbird\netbird.exe"`) {
		t.Errorf("path with spaces should be quoted: %s", p)
	}
	plain := commandPreview(`C:\netbird\netbird.exe`, []string{"expose", "8080"})
	if strings.Contains(plain, `"`) {
		t.Errorf("path without spaces should not be quoted: %s", plain)
	}
}
