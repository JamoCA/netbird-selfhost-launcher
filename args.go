package main

import "strings"

// ExposeOptions holds the form values that become `netbird expose` flags.
// Everything stays a string because the values feed text inputs; the port
// is validated as digits before launch.
type ExposeOptions struct {
	Port         string
	Protocol     string
	UsePassword  bool
	Password     string
	PIN          string
	ExternalPort string
	CustomDomain string
	NamePrefix   string
	UserGroups   string
}

// buildExposeArgs turns the options into the argument list for the netbird
// executable, ending with the positional port.
func buildExposeArgs(o ExposeOptions) []string {
	protocol := strings.TrimSpace(o.Protocol)
	if protocol == "" {
		protocol = "http"
	}
	args := []string{"expose", "--protocol", protocol}
	if o.UsePassword {
		if pw := strings.TrimSpace(o.Password); pw != "" {
			args = append(args, "--with-password", pw)
		}
	}
	if pin := strings.TrimSpace(o.PIN); pin != "" {
		args = append(args, "--with-pin", pin)
	}
	if ext := strings.TrimSpace(o.ExternalPort); ext != "" {
		args = append(args, "--with-external-port", ext)
	}
	if domain := strings.TrimSpace(o.CustomDomain); domain != "" {
		args = append(args, "--with-custom-domain", domain)
	}
	if prefix := strings.TrimSpace(o.NamePrefix); prefix != "" {
		args = append(args, "--with-name-prefix", prefix)
	}
	if groups := strings.TrimSpace(o.UserGroups); groups != "" {
		args = append(args, "--with-user-groups", groups)
	}
	return append(args, strings.TrimSpace(o.Port))
}

// commandPreview renders the full command line for display.
func commandPreview(netbirdPath string, args []string) string {
	exe := netbirdPath
	if strings.Contains(exe, " ") {
		exe = `"` + exe + `"`
	}
	return exe + " " + strings.Join(args, " ")
}
