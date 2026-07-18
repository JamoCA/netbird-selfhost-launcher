package main

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/charmbracelet/bubbles/spinner"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type screen int

const (
	screenSessions screen = iota
	screenLoading
	screenPicker
	screenForm
	screenLaunched
)

var protocols = []string{"http", "https", "tcp", "udp", "tls"}

// form text input slots
const (
	tiPort = iota
	tiPassword
	tiPIN
	tiExternalPort
	tiCustomDomain
	tiNamePrefix
	tiUserGroups
	tiCount
)

// form rows in display order; text rows map to a text input slot
const (
	rowPort = iota
	rowProtocol
	rowPasswordToggle
	rowPassword
	rowPIN
	rowExternalPort
	rowCustomDomain
	rowNamePrefix
	rowUserGroups
	rowLaunch
	rowCount
)

var rowToInput = map[int]int{
	rowPort:         tiPort,
	rowPassword:     tiPassword,
	rowPIN:          tiPIN,
	rowExternalPort: tiExternalPort,
	rowCustomDomain: tiCustomDomain,
	rowNamePrefix:   tiNamePrefix,
	rowUserGroups:   tiUserGroups,
}

var (
	titleStyle    = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.AdaptiveColor{Light: "#005f87", Dark: "#5fd7ff"})
	selectedStyle = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.AdaptiveColor{Light: "#870087", Dark: "#ff87ff"})
	dimStyle      = lipgloss.NewStyle().Faint(true)
	errorStyle    = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.AdaptiveColor{Light: "#af0000", Dark: "#ff5f5f"})
	okStyle       = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.AdaptiveColor{Light: "#008700", Dark: "#5fff5f"})
	previewStyle  = lipgloss.NewStyle().Foreground(lipgloss.AdaptiveColor{Light: "#444444", Dark: "#bbbbbb"})
)

type sessionsScanned struct {
	sessions []ExposeSession
	err      error
}

type serversFetched struct {
	servers []Server
	err     error
}

type exposeLaunched struct {
	pid int
	cmd string
	err error
}

type model struct {
	cfg     Config
	cfgNote string
	scr     screen

	sessions  []ExposeSession
	sesCursor int
	sesStatus string

	spin      spinner.Model
	servers   []Server
	srvCursor int
	loadErr   string

	server      Server
	inputs      [tiCount]textinput.Model
	formRow     int
	usePassword bool
	protocolIdx int
	formErr     string

	launched exposeLaunched
}

func newModel(cfg Config, cfgNote string, sessions []ExposeSession) model {
	m := model{
		cfg:      cfg,
		cfgNote:  cfgNote,
		sessions: sessions,
		spin:     spinner.New(spinner.WithSpinner(spinner.Dot)),
	}
	if len(sessions) > 0 {
		m.scr = screenSessions
	} else {
		m.scr = screenLoading
	}
	return m
}

func (m model) Init() tea.Cmd {
	if m.scr == screenLoading {
		return tea.Batch(m.spin.Tick, fetchServersCmd(m.cfg.CommandBoxPath))
	}
	return nil
}

func fetchServersCmd(boxPath string) tea.Cmd {
	return func() tea.Msg {
		servers, err := fetchServers(boxPath)
		return serversFetched{servers: runningServers(servers), err: err}
	}
}

func scanSessionsCmd() tea.Cmd {
	return func() tea.Msg {
		sessions, err := findExposeSessions()
		return sessionsScanned{sessions: sessions, err: err}
	}
}

func (m model) launchCmd() tea.Cmd {
	netbird := m.cfg.NetbirdPath
	args := buildExposeArgs(m.options())
	preview := commandPreview(netbird, args)
	return func() tea.Msg {
		pid, err := launchExpose(netbird, args)
		return exposeLaunched{pid: pid, cmd: preview, err: err}
	}
}

func (m model) options() ExposeOptions {
	return ExposeOptions{
		Port:         m.inputs[tiPort].Value(),
		Protocol:     protocols[m.protocolIdx],
		UsePassword:  m.usePassword,
		Password:     m.inputs[tiPassword].Value(),
		PIN:          m.inputs[tiPIN].Value(),
		ExternalPort: m.inputs[tiExternalPort].Value(),
		CustomDomain: m.inputs[tiCustomDomain].Value(),
		NamePrefix:   m.inputs[tiNamePrefix].Value(),
		UserGroups:   m.inputs[tiUserGroups].Value(),
	}
}

func (m *model) initForm(s Server) {
	m.server = s
	m.usePassword = false
	m.protocolIdx = 0
	m.formRow = rowPort
	m.formErr = ""
	labels := map[int]string{
		tiPort:         "8080",
		tiPassword:     "",
		tiPIN:          "6 digits",
		tiExternalPort: "same as port",
		tiCustomDomain: "myapp.example.com",
		tiNamePrefix:   "lowercase, digits, hyphens",
		tiUserGroups:   "devops,Backend",
	}
	for i := 0; i < tiCount; i++ {
		ti := textinput.New()
		ti.Prompt = ""
		ti.Placeholder = labels[i]
		ti.CharLimit = 128
		ti.Width = 40
		m.inputs[i] = ti
	}
	m.inputs[tiPort].SetValue(strconv.Itoa(int(s.Port)))
	m.inputs[tiPort].Focus()
}

func (m *model) focusRow(row int) {
	m.formRow = row
	for i := 0; i < tiCount; i++ {
		m.inputs[i].Blur()
	}
	if idx, ok := rowToInput[row]; ok {
		m.inputs[idx].Focus()
	}
}

func validPort(s string) bool {
	n, err := strconv.Atoi(strings.TrimSpace(s))
	return err == nil && n >= 1 && n <= 65535
}

func (m *model) validateForm() string {
	if !validPort(m.inputs[tiPort].Value()) {
		return "local port must be a number between 1 and 65535"
	}
	if ext := strings.TrimSpace(m.inputs[tiExternalPort].Value()); ext != "" && !validPort(ext) {
		return "external port must be a number between 1 and 65535"
	}
	if pin := strings.TrimSpace(m.inputs[tiPIN].Value()); pin != "" {
		if len(pin) != 6 {
			return "PIN must be exactly 6 digits"
		}
		if _, err := strconv.Atoi(pin); err != nil {
			return "PIN must be numeric"
		}
	}
	return ""
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		if msg.String() == "ctrl+c" {
			return m, tea.Quit
		}
	case spinner.TickMsg:
		var cmd tea.Cmd
		m.spin, cmd = m.spin.Update(msg)
		return m, cmd
	case sessionsScanned:
		m.sessions = msg.sessions
		if msg.err != nil {
			m.sesStatus = "scan failed: " + msg.err.Error()
		}
		if m.sesCursor >= len(m.sessions) {
			m.sesCursor = 0
		}
		m.scr = screenSessions
		return m, nil
	case serversFetched:
		if msg.err != nil {
			m.loadErr = msg.err.Error()
		} else {
			m.loadErr = ""
			m.servers = msg.servers
			if m.srvCursor >= len(m.servers) {
				m.srvCursor = 0
			}
		}
		m.scr = screenPicker
		return m, nil
	case exposeLaunched:
		m.launched = msg
		m.scr = screenLaunched
		return m, nil
	}

	switch m.scr {
	case screenSessions:
		return m.updateSessions(msg)
	case screenPicker:
		return m.updatePicker(msg)
	case screenForm:
		return m.updateForm(msg)
	case screenLaunched:
		return m.updateLaunched(msg)
	}
	return m, nil
}

func (m model) updateSessions(msg tea.Msg) (tea.Model, tea.Cmd) {
	key, ok := msg.(tea.KeyMsg)
	if !ok {
		return m, nil
	}
	switch key.String() {
	case "q", "esc":
		return m, tea.Quit
	case "up":
		if m.sesCursor > 0 {
			m.sesCursor--
		}
	case "down":
		if m.sesCursor < len(m.sessions)-1 {
			m.sesCursor++
		}
	case "k":
		if len(m.sessions) > 0 {
			s := m.sessions[m.sesCursor]
			if err := killSession(s.PID); err != nil {
				m.sesStatus = fmt.Sprintf("could not kill PID %d: %v", s.PID, err)
			} else {
				m.sesStatus = fmt.Sprintf("killed PID %d", s.PID)
			}
			return m, scanSessionsCmd()
		}
	case "r":
		m.sesStatus = "rescanning..."
		return m, scanSessionsCmd()
	case "enter", "c":
		m.scr = screenLoading
		return m, tea.Batch(m.spin.Tick, fetchServersCmd(m.cfg.CommandBoxPath))
	}
	return m, nil
}

func (m model) updatePicker(msg tea.Msg) (tea.Model, tea.Cmd) {
	key, ok := msg.(tea.KeyMsg)
	if !ok {
		return m, nil
	}
	switch key.String() {
	case "q":
		return m, tea.Quit
	case "esc":
		return m, scanSessionsCmd()
	case "up":
		if m.srvCursor > 0 {
			m.srvCursor--
		}
	case "down":
		if m.srvCursor < len(m.servers)-1 {
			m.srvCursor++
		}
	case "r":
		m.scr = screenLoading
		return m, tea.Batch(m.spin.Tick, fetchServersCmd(m.cfg.CommandBoxPath))
	case "enter":
		if len(m.servers) > 0 {
			m.initForm(m.servers[m.srvCursor])
			m.scr = screenForm
		}
	}
	return m, nil
}

func (m model) updateForm(msg tea.Msg) (tea.Model, tea.Cmd) {
	key, ok := msg.(tea.KeyMsg)
	if !ok {
		return m, nil
	}
	switch key.String() {
	case "esc":
		m.scr = screenPicker
		return m, nil
	case "tab", "down":
		m.focusRow((m.formRow + 1) % rowCount)
		return m, nil
	case "shift+tab", "up":
		m.focusRow((m.formRow - 1 + rowCount) % rowCount)
		return m, nil
	case "left", "right":
		switch m.formRow {
		case rowProtocol:
			delta := 1
			if key.String() == "left" {
				delta = len(protocols) - 1
			}
			m.protocolIdx = (m.protocolIdx + delta) % len(protocols)
			return m, nil
		case rowPasswordToggle:
			m.togglePassword()
			return m, nil
		}
	case " ", "space":
		switch m.formRow {
		case rowPasswordToggle:
			m.togglePassword()
			return m, nil
		case rowProtocol:
			m.protocolIdx = (m.protocolIdx + 1) % len(protocols)
			return m, nil
		}
	case "enter":
		if m.formRow == rowLaunch {
			if err := m.validateForm(); err != "" {
				m.formErr = err
				return m, nil
			}
			m.formErr = ""
			return m, m.launchCmd()
		}
		m.focusRow((m.formRow + 1) % rowCount)
		return m, nil
	}
	if idx, ok := rowToInput[m.formRow]; ok {
		var cmd tea.Cmd
		m.inputs[idx], cmd = m.inputs[idx].Update(msg)
		return m, cmd
	}
	return m, nil
}

func (m *model) togglePassword() {
	m.usePassword = !m.usePassword
	if m.usePassword && strings.TrimSpace(m.inputs[tiPassword].Value()) == "" {
		m.inputs[tiPassword].SetValue(m.server.Name)
	}
}

func (m model) updateLaunched(msg tea.Msg) (tea.Model, tea.Cmd) {
	key, ok := msg.(tea.KeyMsg)
	if !ok {
		return m, nil
	}
	switch key.String() {
	case "q":
		return m, tea.Quit
	case "enter", "esc":
		return m, scanSessionsCmd()
	}
	return m, nil
}

func (m model) View() string {
	var b strings.Builder
	b.WriteString(titleStyle.Render("NetBird Expose Launcher") + "\n\n")
	if m.cfgNote != "" {
		b.WriteString(dimStyle.Render(m.cfgNote) + "\n\n")
	}
	switch m.scr {
	case screenSessions:
		m.viewSessions(&b)
	case screenLoading:
		b.WriteString(m.spin.View() + " Reading CommandBox server list (this takes a few seconds)...\n")
	case screenPicker:
		m.viewPicker(&b)
	case screenForm:
		m.viewForm(&b)
	case screenLaunched:
		m.viewLaunched(&b)
	}
	return b.String()
}

func (m model) viewSessions(b *strings.Builder) {
	b.WriteString("Active netbird expose sessions:\n\n")
	if len(m.sessions) == 0 {
		b.WriteString(dimStyle.Render("  (none)") + "\n")
	}
	for i, s := range m.sessions {
		line := fmt.Sprintf("PID %-7d %s", s.PID, s.Cmdline)
		if i == m.sesCursor {
			b.WriteString(selectedStyle.Render("> "+line) + "\n")
		} else {
			b.WriteString("  " + line + "\n")
		}
	}
	if m.sesStatus != "" {
		b.WriteString("\n" + dimStyle.Render(m.sesStatus) + "\n")
	}
	b.WriteString("\n" + dimStyle.Render("up/down move   k kill selected   r rescan   enter continue to servers   q quit") + "\n")
}

func (m model) viewPicker(b *strings.Builder) {
	b.WriteString("Running CommandBox servers:\n\n")
	if m.loadErr != "" {
		b.WriteString(errorStyle.Render("  "+m.loadErr) + "\n")
	} else if len(m.servers) == 0 {
		b.WriteString(dimStyle.Render("  No servers are running. Start one with: box server start") + "\n")
	}
	for i, s := range m.servers {
		line := fmt.Sprintf("%-28s %-16s %s:%d", s.Name, s.EngineLabel(), s.Host, int(s.Port))
		if i == m.srvCursor {
			b.WriteString(selectedStyle.Render("> "+line) + "\n")
		} else {
			b.WriteString("  " + line + "\n")
		}
	}
	b.WriteString("\n" + dimStyle.Render("up/down move   enter select   r refresh   esc sessions   q quit") + "\n")
}

func (m model) viewForm(b *strings.Builder) {
	b.WriteString("Expose " + selectedStyle.Render(m.server.Name) + fmt.Sprintf("  (%s on %s:%d)\n\n", m.server.EngineLabel(), m.server.Host, int(m.server.Port)))

	row := func(r int, label, value string) {
		marker := "  "
		if m.formRow == r {
			marker = selectedStyle.Render("> ")
		}
		b.WriteString(fmt.Sprintf("%s%-18s %s\n", marker, label, value))
	}

	row(rowPort, "Local port", m.inputs[tiPort].View())
	row(rowProtocol, "Protocol", "< "+protocols[m.protocolIdx]+" >")
	check := "[ ]"
	if m.usePassword {
		check = "[x]"
	}
	row(rowPasswordToggle, "Password protect", check+dimStyle.Render("  (space toggles; defaults to the server name)"))
	if m.usePassword {
		row(rowPassword, "Password", m.inputs[tiPassword].View())
	} else {
		row(rowPassword, "Password", dimStyle.Render("(disabled)"))
	}
	row(rowPIN, "PIN", m.inputs[tiPIN].View())
	row(rowExternalPort, "External port", m.inputs[tiExternalPort].View())
	row(rowCustomDomain, "Custom domain", m.inputs[tiCustomDomain].View())
	row(rowNamePrefix, "Name prefix", m.inputs[tiNamePrefix].View())
	row(rowUserGroups, "User groups", m.inputs[tiUserGroups].View())

	launch := "[ Launch ]"
	if m.formRow == rowLaunch {
		launch = selectedStyle.Render("> [ Launch ]")
	} else {
		launch = "  " + launch
	}
	b.WriteString("\n" + launch + "\n")
	if m.formErr != "" {
		b.WriteString(errorStyle.Render("  "+m.formErr) + "\n")
	}
	b.WriteString("\n" + previewStyle.Render("  "+commandPreview(m.cfg.NetbirdPath, buildExposeArgs(m.options()))) + "\n")
	b.WriteString("\n" + dimStyle.Render("tab/up/down move   left/right cycle   enter launch   esc back   ctrl+c quit") + "\n")
}

func (m model) viewLaunched(b *strings.Builder) {
	if m.launched.err != nil {
		b.WriteString(errorStyle.Render("Launch failed: "+m.launched.err.Error()) + "\n")
	} else {
		b.WriteString(okStyle.Render(fmt.Sprintf("Launched (PID %d)", m.launched.pid)) + "\n\n")
		b.WriteString("  " + m.launched.cmd + "\n\n")
		b.WriteString("  The public URL is printed in the new console window.\n")
		b.WriteString("  Closing that window (or Ctrl+C inside it) ends the session.\n")
	}
	b.WriteString("\n" + dimStyle.Render("enter back to sessions   q quit") + "\n")
}
