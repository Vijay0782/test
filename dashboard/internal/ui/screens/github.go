package screens

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/santifer/career-ops/dashboard/internal/model"
	"github.com/santifer/career-ops/dashboard/internal/theme"
)

// GitHubOpenReportMsg requests opening a GitHub report in the viewer.
type GitHubOpenReportMsg struct {
	Path  string
	Title string
}

// GitHubClosedMsg is emitted when the GitHub screen is dismissed.
type GitHubClosedMsg struct{}

type gitHubTab struct {
	filter string
	label  string
}

var gitHubTabs = []gitHubTab{
	{"all", "ALL"},
	{"users", "USERS"},
	{"repo", "REPOS"},
	{"org", "ORGS"},
}

// GitHubModel implements the GitHub reports dashboard screen.
type GitHubModel struct {
	entries      []model.GitHubReport
	filtered     []model.GitHubReport
	metrics      model.GitHubMetrics
	cursor       int
	scrollOffset int
	activeTab    int
	width, height int
	theme        theme.Theme
	careerOpsPath string
	searchQuery  string
	searchInput  bool
}

// NewGitHubModel creates a new GitHub reports screen.
func NewGitHubModel(t theme.Theme, reports []model.GitHubReport, metrics model.GitHubMetrics, width, height int, careerOpsPath string) GitHubModel {
	m := GitHubModel{
		entries:      reports,
		metrics:      metrics,
		activeTab:    0,
		width:        width,
		height:       height,
		theme:        t,
		careerOpsPath: careerOpsPath,
	}
	m.applyFilter()
	return m
}

func (m GitHubModel) Init() tea.Cmd { return nil }

func (m *GitHubModel) Resize(width, height int) {
	m.width = width
	m.height = height
}

func (m GitHubModel) Width() int { return m.width }
func (m GitHubModel) Height() int { return m.height }

func (m *GitHubModel) WithReloadedData(reports []model.GitHubReport, metrics model.GitHubMetrics) *GitHubModel {
	selectedSlug := ""
	if m.cursor >= 0 && m.cursor < len(m.filtered) {
		selectedSlug = m.filtered[m.cursor].Slug
	}

	reloaded := NewGitHubModel(m.theme, reports, metrics, m.width, m.height, m.careerOpsPath)
	reloaded.activeTab = m.activeTab
	reloaded.searchQuery = m.searchQuery
	reloaded.searchInput = m.searchInput
	reloaded.applyFilter()

	for i, r := range reloaded.filtered {
		if r.Slug == selectedSlug {
			reloaded.cursor = i
			reloaded.adjustScroll()
			return &reloaded
		}
	}

	if m.cursor >= len(reloaded.filtered) && len(reloaded.filtered) > 0 {
		reloaded.cursor = len(reloaded.filtered) - 1
	} else if m.cursor > 0 && m.cursor < len(reloaded.filtered) {
		reloaded.cursor = m.cursor
	}
	reloaded.adjustScroll()
	return &reloaded
}

func (m GitHubModel) CurrentReport() (model.GitHubReport, bool) {
	if m.cursor < 0 || m.cursor >= len(m.filtered) {
		return model.GitHubReport{}, false
	}
	return m.filtered[m.cursor], true
}

// Update handles key events, returning the model and optionally a command.
// Note: 'm' key for cycling views is NOT handled here — it's intercepted in main.go.
func (m GitHubModel) Update(msg tea.Msg) (GitHubModel, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		if m.searchInput {
			return m.handleSearchInput(msg)
		}
		return m.handleKey(msg)
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		return m, nil
	}
	return m, nil
}

func (m GitHubModel) handleKey(msg tea.KeyMsg) (GitHubModel, tea.Cmd) {
	switch msg.String() {
	case "esc":
		if m.searchQuery != "" {
			m.searchQuery = ""
			m.applyFilter()
			m.cursor = 0
			m.scrollOffset = 0
			return m, nil
		}
		return m, nil

	case "q":
		return m, func() tea.Msg { return GitHubClosedMsg{} }

	case "enter":
		if r, ok := m.CurrentReport(); ok {
			return m, func() tea.Msg {
				return GitHubOpenReportMsg{
					Path:  r.Path,
					Title: r.Title,
				}
			}
		}

	case "/":
		m.searchInput = true
		return m, nil

	case "down", "j":
		if len(m.filtered) > 0 {
			m.cursor++
			if m.cursor >= len(m.filtered) {
				m.cursor = len(m.filtered) - 1
			}
			m.adjustScroll()
		}

	case "up", "k":
		if len(m.filtered) > 0 {
			m.cursor--
			if m.cursor < 0 {
				m.cursor = 0
			}
			m.adjustScroll()
		}

	case "f", "right", "l":
		m.activeTab++
		if m.activeTab >= len(gitHubTabs) {
			m.activeTab = 0
		}
		m.applyFilter()
		m.cursor = 0
		m.scrollOffset = 0

	case "left", "h":
		m.activeTab--
		if m.activeTab < 0 {
			m.activeTab = len(gitHubTabs) - 1
		}
		m.applyFilter()
		m.cursor = 0
		m.scrollOffset = 0

	case "g":
		if len(m.filtered) > 0 {
			m.cursor = 0
			m.scrollOffset = 0
		}

	case "G":
		if len(m.filtered) > 0 {
			m.cursor = len(m.filtered) - 1
			m.adjustScroll()
		}
	}

	return m, nil
}

func (m GitHubModel) handleSearchInput(msg tea.KeyMsg) (GitHubModel, tea.Cmd) {
	switch msg.String() {
	case "esc":
		m.searchInput = false
		m.searchQuery = ""
		m.applyFilter()
		m.cursor = 0
		m.scrollOffset = 0
		return m, nil

	case "enter":
		m.searchInput = false
		return m, nil

	case "backspace":
		if len(m.searchQuery) > 0 {
			runes := []rune(m.searchQuery)
			m.searchQuery = string(runes[:len(runes)-1])
			m.applyFilter()
			m.cursor = 0
			m.scrollOffset = 0
		}
		return m, nil

	case "ctrl+u":
		m.searchQuery = ""
		m.applyFilter()
		m.cursor = 0
		m.scrollOffset = 0
		return m, nil
	}

	if r := msg.Runes; len(r) > 0 {
		m.searchQuery += strings.ToLower(string(r))
		m.applyFilter()
		m.cursor = 0
		m.scrollOffset = 0
		return m, nil
	}
	return m, nil
}

func matchesGitHubSearch(r model.GitHubReport, query string) bool {
	if query == "" {
		return true
	}
	q := strings.ToLower(query)
	return strings.Contains(strings.ToLower(r.Title), q) ||
		strings.Contains(strings.ToLower(r.Slug), q) ||
		strings.Contains(strings.ToLower(r.Type), q)
}

func (m *GitHubModel) applyFilter() {
	var filtered []model.GitHubReport

	currentFilter := gitHubTabs[m.activeTab].filter
	for _, r := range m.entries {
		if !matchesGitHubSearch(r, m.searchQuery) {
			continue
		}
		if currentFilter == "all" || r.Type == currentFilter {
			filtered = append(filtered, r)
		}
	}

	m.filtered = filtered
}

func (m GitHubModel) chromeRowsFixed() int {
	rows := 7
	if m.searchInput || m.searchQuery != "" {
		rows++
	}
	return rows
}

func (m *GitHubModel) adjustScroll() {
	availHeight := m.height - m.chromeRowsFixed() - 1
	if availHeight < 3 {
		availHeight = 3
	}
	margin := 3

	if m.cursor >= m.scrollOffset+availHeight-margin {
		m.scrollOffset = m.cursor - availHeight + margin + 1
	}
	if m.cursor < m.scrollOffset+margin {
		m.scrollOffset = m.cursor - margin
	}
	if m.scrollOffset < 0 {
		m.scrollOffset = 0
	}
}

// View renders the GitHub reports screen.
func (m GitHubModel) View() string {
	header := m.renderHeader()
	tabs := m.renderTabs()
	countBar := m.renderCountBar()
	searchBar := m.renderSearchBar()
	body := m.renderBody()
	help := m.renderHelp()

	bodyLines := strings.Split(body, "\n")
	if m.scrollOffset > 0 && m.scrollOffset < len(bodyLines) {
		bodyLines = bodyLines[m.scrollOffset:]
	}

	availHeight := m.height - m.chromeRowsFixed()
	if availHeight < 3 {
		availHeight = 3
	}
	if len(bodyLines) > availHeight {
		bodyLines = bodyLines[:availHeight]
	}
	body = strings.Join(bodyLines, "\n")

	colHeader := m.renderColumnHeader()
	sections := []string{header, tabs, countBar, colHeader}
	if searchBar != "" {
		sections = append(sections, searchBar)
	}
	sections = append(sections, body, help)
	return lipgloss.JoinVertical(lipgloss.Left, sections...)
}

func (m GitHubModel) renderSearchBar() string {
	if !m.searchInput && m.searchQuery == "" {
		return ""
	}

	style := lipgloss.NewStyle().Foreground(m.theme.Text).Width(m.width).Padding(0, 2)
	prompt := lipgloss.NewStyle().Bold(true).Foreground(m.theme.Blue).Render("/")
	queryStyle := lipgloss.NewStyle().Foreground(m.theme.Text)
	hintStyle := lipgloss.NewStyle().Foreground(m.theme.Subtext)

	display := queryStyle.Render(m.searchQuery)
	if m.searchInput {
		display += lipgloss.NewStyle().Foreground(m.theme.Blue).Render("█")
	}

	count := m.countForFilter(gitHubTabs[m.activeTab].filter)
	matchInfo := hintStyle.Render(fmt.Sprintf("  %d/%d matching", len(m.filtered), count))

	hint := ""
	if m.searchInput {
		hint = hintStyle.Render("   Enter: keep   Esc: cancel   Ctrl+U: clear")
	} else {
		hint = hintStyle.Render("   Esc: clear   /: edit")
	}

	return style.Render(prompt + " " + display + matchInfo + hint)
}

func (m GitHubModel) renderHeader() string {
	style := lipgloss.NewStyle().Bold(true).Foreground(m.theme.Text).Background(m.theme.Surface).Width(m.width).Padding(0, 2)
	right := lipgloss.NewStyle().Foreground(m.theme.Subtext)
	info := right.Render(fmt.Sprintf("%d total", m.metrics.Total))
	title := lipgloss.NewStyle().Bold(true).Foreground(m.theme.Peach).Render("GITHUB REPORTS")
	gap := m.width - lipgloss.Width(title) - lipgloss.Width(info) - 4
	if gap < 1 {
		gap = 1
	}
	return style.Render(title + strings.Repeat(" ", gap) + info)
}

func (m GitHubModel) renderTabs() string {
	var tabs []string
	var underParts []string

	for i, tab := range gitHubTabs {
		count := m.countForFilter(tab.filter)
		label := fmt.Sprintf(" %s (%d) ", tab.label, count)
		if i == m.activeTab {
			style := lipgloss.NewStyle().Bold(true).Foreground(m.theme.Blue).Padding(0, 0)
			tabs = append(tabs, style.Render(label))
			underParts = append(underParts, strings.Repeat("━", lipgloss.Width(label)))
		} else {
			style := lipgloss.NewStyle().Foreground(m.theme.Subtext).Padding(0, 0)
			tabs = append(tabs, style.Render(label))
			underParts = append(underParts, strings.Repeat("─", lipgloss.Width(label)))
		}
	}

	row := lipgloss.JoinHorizontal(lipgloss.Top, tabs...)
	underline := lipgloss.NewStyle().Foreground(m.theme.Overlay).Render(strings.Join(underParts, ""))
	padStyle := lipgloss.NewStyle().Padding(0, 1)
	return padStyle.Render(row) + "\n" + padStyle.Render(underline)
}

func (m GitHubModel) countForFilter(filter string) int {
	count := 0
	for _, r := range m.entries {
		if filter == "all" || r.Type == filter {
			count++
		}
	}
	return count
}

func (m GitHubModel) renderCountBar() string {
	style := lipgloss.NewStyle().Foreground(m.theme.Subtext).Width(m.width).Padding(0, 2)
	count := fmt.Sprintf("%d shown", len(m.filtered))
	return style.Render(count)
}

func (m GitHubModel) renderColumnHeader() string {
	typeW, numW := 4, 4
	leftEnd := 1 + typeW + 1 + numW + 1 // = 11
	titleMaxW := m.width - leftEnd - 14
	if titleMaxW < 15 {
		titleMaxW = 15
	}

	h := lipgloss.NewStyle().Foreground(m.theme.Subtext).Bold(true)
	cell := func(label string, width int) string {
		return h.Width(width).Render(truncateRunes(label, width))
	}

	typeH := cell("TYPE", typeW)
	numH := cell("#", numW)
	titleH := cell("REPORT", titleMaxW)
	dateH := h.Render("DATE")

	line := " " + typeH + " " + numH + " " + titleH + strings.Repeat(" ", m.width-leftEnd-titleMaxW-lipgloss.Width(dateH)-2) + dateH

	padStyle := lipgloss.NewStyle().Padding(0, 2)
	return padStyle.Render(line)
}

func (m GitHubModel) renderBody() string {
	if len(m.filtered) == 0 {
		emptyStyle := lipgloss.NewStyle().Foreground(m.theme.Subtext).Padding(1, 2)
		msg := "No GitHub reports match this filter"
		if m.searchQuery != "" {
			msg = fmt.Sprintf("No results for \"%s\"", m.searchQuery)
		}
		return emptyStyle.Render(msg)
	}

	var lines []string

	for i, r := range m.filtered {
		selected := i == m.cursor
		lines = append(lines, m.renderReportLine(r, selected))
	}

	return strings.Join(lines, "\n")
}

func (m GitHubModel) renderReportLine(r model.GitHubReport, selected bool) string {
	padStyle := lipgloss.NewStyle().Padding(0, 2)
	selStyle := lipgloss.NewStyle().Background(m.theme.Overlay)

	typeColors := map[string]lipgloss.Color{
		"users": m.theme.Green,
		"repo":  m.theme.Blue,
		"org":   m.theme.Mauve,
	}
	typeLabels := map[string]string{
		"users": "USR",
		"repo":  "REP",
		"org":   "ORG",
	}
	typeColor, ok := typeColors[r.Type]
	if !ok {
		typeColor = m.theme.Subtext
	}
	typeLabel, ok := typeLabels[r.Type]
	if !ok {
		typeLabel = strings.ToUpper(r.Type[:3])
	}

	typeW := 4
	numW := 4
	typeStyle := lipgloss.NewStyle().Foreground(typeColor).Bold(true).Width(typeW).Render(typeLabel)
	numStyle := lipgloss.NewStyle().Foreground(m.theme.Subtext).Width(numW).Render(fmt.Sprintf("%03d", r.Number))

	// Title with slug fallback
	title := r.Title
	if title == "" {
		title = r.Slug
	}

	// Date
	dateStyle := lipgloss.NewStyle().Foreground(m.theme.Subtext)

	// Calculate widths
	left := " " + typeStyle + " " + numStyle + " "
	leftEnd := 1 + typeW + 1 + numW + 1 // = 11

	titleMaxW := m.width - leftEnd - 14 // 14 for date + margin
	if titleMaxW < 15 {
		titleMaxW = 15
	}
	titleStyle := lipgloss.NewStyle().Foreground(m.theme.Text)
	titleText := truncateRunes(title, titleMaxW)
	titleRendered := titleStyle.Render(titleText)

	dateText := dateStyle.Render(r.Date)
	gap := m.width - leftEnd - lipgloss.Width(titleRendered) - lipgloss.Width(dateText) - 2
	if gap < 1 {
		gap = 1
	}

	line := left + titleRendered + strings.Repeat(" ", gap) + dateText

	if selected {
		return padStyle.Render(selStyle.Render(line))
	}
	return padStyle.Render(line)
}

func (m GitHubModel) renderHelp() string {
	style := lipgloss.NewStyle().Foreground(m.theme.Subtext).Background(m.theme.Surface).Width(m.width).Padding(0, 1)
	keyStyle := lipgloss.NewStyle().Bold(true).Foreground(m.theme.Text)
	descStyle := lipgloss.NewStyle().Foreground(m.theme.Subtext)

	if m.searchInput {
		return style.Render(
			keyStyle.Render("type") + descStyle.Render(" filter live  ") +
				keyStyle.Render("Enter") + descStyle.Render(" keep  ") +
				keyStyle.Render("Ctrl+U") + descStyle.Render(" clear  ") +
				keyStyle.Render("Esc") + descStyle.Render(" cancel"))
	}

	brand := lipgloss.NewStyle().Foreground(m.theme.Overlay).Render("career-ops by santifer.io")

	keys := keyStyle.Render("↑↓/jk") + descStyle.Render(" nav  ") +
		keyStyle.Render("←→/hl") + descStyle.Render(" tabs  ") +
		keyStyle.Render("/") + descStyle.Render(" search  ") +
		keyStyle.Render("Enter") + descStyle.Render(" open  ") +
		keyStyle.Render("m") + descStyle.Render(" cycle  ") +
		keyStyle.Render("q") + descStyle.Render(" quit")

	gap := m.width - lipgloss.Width(keys) - lipgloss.Width(brand) - 2
	if gap < 1 {
		gap = 1
	}

	return style.Render(keys + strings.Repeat(" ", gap) + brand)
}
