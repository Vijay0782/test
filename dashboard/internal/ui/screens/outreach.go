package screens

import (
	"fmt"
	"sort"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/santifer/career-ops/dashboard/internal/data"
	"github.com/santifer/career-ops/dashboard/internal/model"
	"github.com/santifer/career-ops/dashboard/internal/theme"
)

// OutreachClosedMsg is emitted when the outreach screen is dismissed.
type OutreachClosedMsg struct{}

// OutreachOpenProgressMsg is emitted when outreach progress screen should open.
type OutreachOpenProgressMsg struct{}

// OutreachUpdateStatusMsg requests a status update for an outreach entry.
type OutreachUpdateStatusMsg struct {
	CareerOpsPath string
	Entry         model.OutreachEntry
	NewStatus     string
}

// OutreachFollowupMsg records a follow-up as sent for an outreach entry.
type OutreachFollowupMsg struct {
	CareerOpsPath string
	Entry         model.OutreachEntry
}

// Sort modes
const (
	sortOutNone    = ""
	sortOutDate    = "date"
	sortOutCompany = "company"
	sortOutStatus  = "status"
)

// Filter modes
const (
	filterOutAll      = "all"
	filterOutSent     = "sent"
	filterOutOpened   = "opened"
	filterOutReplied  = "responded"
	filterOutMeeting  = "meeting"
	filterOutDead     = "dead"
)

type outreachTab struct {
	filter string
	label  string
}

var outreachTabs = []outreachTab{
	{filterOutAll, "ALL"},
	{filterOutSent, "SENT"},
	{filterOutOpened, "OPENED"},
	{filterOutReplied, "RESPONDED"},
	{filterOutMeeting, "MEETING"},
	{filterOutDead, "DEAD"},
}

var outreachSortCycle = []string{sortOutDate, sortOutCompany, sortOutStatus}

var outreachStatusGroupOrder = []string{"meeting", "responded", "opened", "sent", "no_response", "rejected", "discarded"}

var outreachStatusOptions = []string{"Sent", "Opened", "Responded", "Meeting", "No Response", "Rejected", "Discarded"}

// OutreachModel implements the outreach dashboard screen.
type OutreachModel struct {
	entries       []model.OutreachEntry
	filtered      []model.OutreachEntry
	metrics       model.OutreachMetrics
	cursor        int
	scrollOffset  int
	sortMode      string
	activeTab     int
	viewMode      string // "grouped" or "flat"
	width, height int
	theme         theme.Theme
	careerOpsPath string
	searchQuery   string
	searchInput   bool
	statusPicker  bool
	statusCursor  int
}

// NewOutreachModel creates a new outreach screen.
func NewOutreachModel(t theme.Theme, entries []model.OutreachEntry, metrics model.OutreachMetrics, width, height int, careerOpsPath string) OutreachModel {
	m := OutreachModel{
		entries:       entries,
		metrics:       metrics,
		sortMode:      sortOutDate,
		activeTab:     0,
		viewMode:      "grouped",
		width:         width,
		height:        height,
		theme:         t,
		careerOpsPath: careerOpsPath,
	}
	m.applyFilterAndSort()
	return m
}

func (m OutreachModel) Init() tea.Cmd { return nil }

func (m *OutreachModel) Resize(width, height int) {
	m.width = width
	m.height = height
}

func (m OutreachModel) Width() int { return m.width }
func (m OutreachModel) Height() int { return m.height }

func (m *OutreachModel) WithReloadedData(entries []model.OutreachEntry, metrics model.OutreachMetrics) OutreachModel {
	selectedCompany := ""
	selectedContact := ""
	if m.cursor >= 0 && m.cursor < len(m.filtered) {
		selectedCompany = m.filtered[m.cursor].Company
		selectedContact = m.filtered[m.cursor].Contact
	}

	reloaded := NewOutreachModel(m.theme, entries, metrics, m.width, m.height, m.careerOpsPath)
	reloaded.sortMode = m.sortMode
	reloaded.activeTab = m.activeTab
	reloaded.viewMode = m.viewMode
	reloaded.searchQuery = m.searchQuery
	reloaded.searchInput = m.searchInput
	reloaded.applyFilterAndSort()

	for i, e := range reloaded.filtered {
		if e.Company == selectedCompany && e.Contact == selectedContact {
			reloaded.cursor = i
			reloaded.adjustScroll()
			return reloaded
		}
	}

	if m.cursor >= len(reloaded.filtered) && len(reloaded.filtered) > 0 {
		reloaded.cursor = len(reloaded.filtered) - 1
	} else if m.cursor > 0 && m.cursor < len(reloaded.filtered) {
		reloaded.cursor = m.cursor
	}
	reloaded.adjustScroll()
	return reloaded
}

func (m OutreachModel) CurrentEntry() (model.OutreachEntry, bool) {
	if m.cursor < 0 || m.cursor >= len(m.filtered) {
		return model.OutreachEntry{}, false
	}
	return m.filtered[m.cursor], true
}

func (m OutreachModel) Update(msg tea.Msg) (OutreachModel, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		if m.statusPicker {
			return m.handleStatusPicker(msg)
		}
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

func (m OutreachModel) handleKey(msg tea.KeyMsg) (OutreachModel, tea.Cmd) {
	switch msg.String() {
	case "esc":
		if m.searchQuery != "" {
			m.searchQuery = ""
			m.applyFilterAndSort()
			m.cursor = 0
			m.scrollOffset = 0
			return m, nil
		}
		return m, nil

	case "q":
		return m, func() tea.Msg { return OutreachClosedMsg{} }

	case "c":
		if len(m.filtered) > 0 {
			m.statusPicker = true
			m.statusCursor = 0
		}
		return m, nil

	case "F":
		if m.statusPicker || m.searchInput {
			break
		}
		if e, ok := m.CurrentEntry(); ok {
			return m, func() tea.Msg {
				return OutreachFollowupMsg{
					CareerOpsPath: m.careerOpsPath,
					Entry:         e,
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

	case "s":
		for i, s := range outreachSortCycle {
			if s == m.sortMode {
				m.sortMode = outreachSortCycle[(i+1)%len(outreachSortCycle)]
				break
			}
		}
		m.applyFilterAndSort()
		m.cursor = 0
		m.scrollOffset = 0

	case "f", "right", "l":
		m.activeTab++
		if m.activeTab >= len(outreachTabs) {
			m.activeTab = 0
		}
		m.applyFilterAndSort()
		m.cursor = 0
		m.scrollOffset = 0

	case "left", "h":
		m.activeTab--
		if m.activeTab < 0 {
			m.activeTab = len(outreachTabs) - 1
		}
		m.applyFilterAndSort()
		m.cursor = 0
		m.scrollOffset = 0

	case "v":
		if m.viewMode == "grouped" {
			m.viewMode = "flat"
		} else {
			m.viewMode = "grouped"
		}

	case "p":
		return m, func() tea.Msg { return OutreachOpenProgressMsg{} }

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

	case "pgdown", "ctrl+d":
		if len(m.filtered) > 0 {
			halfPage := m.height / 2
			if halfPage < 1 {
				halfPage = 1
			}
			m.cursor += halfPage
			if m.cursor >= len(m.filtered) {
				m.cursor = len(m.filtered) - 1
			}
			m.adjustScroll()
		}

	case "pgup", "ctrl+u":
		if len(m.filtered) > 0 {
			halfPage := m.height / 2
			if halfPage < 1 {
				halfPage = 1
			}
			m.cursor -= halfPage
			if m.cursor < 0 {
				m.cursor = 0
			}
			m.adjustScroll()
		}
	}

	return m, nil
}

func (m OutreachModel) handleStatusPicker(msg tea.KeyMsg) (OutreachModel, tea.Cmd) {
	switch msg.String() {
	case "esc", "q":
		m.statusPicker = false
		return m, nil

	case "down", "j":
		m.statusCursor++
		if m.statusCursor >= len(outreachStatusOptions) {
			m.statusCursor = len(outreachStatusOptions) - 1
		}

	case "up", "k":
		m.statusCursor--
		if m.statusCursor < 0 {
			m.statusCursor = 0
		}

	case "enter":
		m.statusPicker = false
		if e, ok := m.CurrentEntry(); ok {
			newStatus := outreachStatusOptions[m.statusCursor]
			return m, func() tea.Msg {
				return OutreachUpdateStatusMsg{
					CareerOpsPath: m.careerOpsPath,
					Entry:         e,
					NewStatus:     newStatus,
				}
			}
		}
	}
	return m, nil
}

func (m OutreachModel) handleSearchInput(msg tea.KeyMsg) (OutreachModel, tea.Cmd) {
	switch msg.String() {
	case "esc":
		m.searchInput = false
		m.searchQuery = ""
		m.applyFilterAndSort()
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
			m.applyFilterAndSort()
			m.cursor = 0
			m.scrollOffset = 0
		}
		return m, nil

	case "ctrl+u":
		m.searchQuery = ""
		m.applyFilterAndSort()
		m.cursor = 0
		m.scrollOffset = 0
		return m, nil
	}

	if r := msg.Runes; len(r) > 0 {
		m.searchQuery += strings.ToLower(string(r))
		m.applyFilterAndSort()
		m.cursor = 0
		m.scrollOffset = 0
		return m, nil
	}
	return m, nil
}

func matchesOutreachSearch(e model.OutreachEntry, query string) bool {
	if query == "" {
		return true
	}
	q := strings.ToLower(query)
	return strings.Contains(strings.ToLower(e.Company), q) ||
		strings.Contains(strings.ToLower(e.Contact), q) ||
		strings.Contains(strings.ToLower(e.Title), q) ||
		strings.Contains(strings.ToLower(e.Notes), q) ||
		strings.Contains(strings.ToLower(e.Summary), q)
}

func (m *OutreachModel) applyFilterAndSort() {
	var filtered []model.OutreachEntry

	currentFilter := outreachTabs[m.activeTab].filter
	for _, e := range m.entries {
		if !matchesOutreachSearch(e, m.searchQuery) {
			continue
		}
		switch currentFilter {
		case filterOutAll:
			filtered = append(filtered, e)
		case filterOutDead:
			if e.Status == "no_response" || e.Status == "rejected" || e.Status == "discarded" {
				filtered = append(filtered, e)
			}
		default:
			if e.Status == currentFilter {
				filtered = append(filtered, e)
			}
		}
	}

	if m.viewMode == "grouped" {
		sort.SliceStable(filtered, func(i, j int) bool {
			pi := data.StatusPriorityOutreach(filtered[i].Status)
			pj := data.StatusPriorityOutreach(filtered[j].Status)
			if pi != pj {
				return pi < pj
			}
			return filtered[i].Date > filtered[j].Date
		})
	} else {
		data.SortOutreachEntriesAlias(filtered, m.sortMode)
	}

	m.filtered = filtered
}

func (m OutreachModel) chromeRowsFixed() int {
	rows := 8
	if m.searchInput || m.searchQuery != "" {
		rows++
	}
	if m.statusPicker {
		rows += 3 + len(outreachStatusOptions)
	}
	return rows
}

const outreachPreviewBudget = 5

func (m *OutreachModel) adjustScroll() {
	availHeight := m.height - m.chromeRowsFixed() - outreachPreviewBudget
	if availHeight < 5 {
		availHeight = 5
	}
	line := m.cursorLineEstimate()
	margin := 3

	if line >= m.scrollOffset+availHeight-margin {
		m.scrollOffset = line - availHeight + margin + 1
	}
	if line < m.scrollOffset+margin {
		m.scrollOffset = line - margin
	}
	if m.scrollOffset < 0 {
		m.scrollOffset = 0
	}
}

func (m OutreachModel) cursorLineEstimate() int {
	line := 0
	prevStatus := ""
	for i := range m.filtered {
		if m.viewMode == "grouped" && m.filtered[i].Status != prevStatus {
			line++
			prevStatus = m.filtered[i].Status
		}
		if i == m.cursor {
			return line
		}
		line += m.entryTotalLines(i)
	}
	return line
}

// View renders the outreach screen.
func (m OutreachModel) View() string {
	header := m.renderHeader()
	tabs := m.renderTabs()
	metricsBar := m.renderMetrics()
	sortBar := m.renderSortBar()
	searchBar := m.renderSearchBar()
	body := m.renderBody()
	preview := m.renderPreview()
	picker := m.renderStatusPicker()
	help := m.renderHelp()

	bodyLines := strings.Split(body, "\n")
	if m.scrollOffset > 0 && m.scrollOffset < len(bodyLines) {
		bodyLines = bodyLines[m.scrollOffset:]
	}

	pickerLines := 0
	if picker != "" {
		pickerLines = strings.Count(picker, "\n") + 1
	}
	previewLines := strings.Count(preview, "\n") + 1
	availHeight := m.height - m.chromeRowsFixed() - previewLines - pickerLines
	if availHeight < 3 {
		availHeight = 3
	}
	if len(bodyLines) > availHeight {
		bodyLines = bodyLines[:availHeight]
	}
	body = strings.Join(bodyLines, "\n")

	colHeader := m.renderColumnHeader()
	sections := []string{header, tabs, metricsBar, sortBar, colHeader}
	if searchBar != "" {
		sections = append(sections, searchBar)
	}
	sections = append(sections, body, preview)
	if picker != "" {
		sections = append(sections, picker)
	}
	sections = append(sections, help)
	return lipgloss.JoinVertical(lipgloss.Left, sections...)
}

func (m OutreachModel) renderSearchBar() string {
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

	tabFilter := outreachTabs[m.activeTab].filter
	count := m.countForFilter(tabFilter)
	matchInfo := hintStyle.Render(fmt.Sprintf("  %d/%d matching", len(m.filtered), count))

	hint := ""
	if m.searchInput {
		hint = hintStyle.Render("   Enter: keep   Esc: cancel   Ctrl+U: clear")
	} else {
		hint = hintStyle.Render("   Esc: clear   /: edit")
	}

	return style.Render(prompt + " " + display + matchInfo + hint)
}

func (m OutreachModel) renderHeader() string {
	style := lipgloss.NewStyle().Bold(true).Foreground(m.theme.Text).Background(m.theme.Surface).Width(m.width).Padding(0, 2)
	right := lipgloss.NewStyle().Foreground(m.theme.Subtext)
	info := right.Render(fmt.Sprintf("%d total | Response rate: %.0f%%", m.metrics.Total, m.metrics.ResponseRate))
	title := lipgloss.NewStyle().Bold(true).Foreground(m.theme.Mauve).Render("OUTREACH")
	gap := m.width - lipgloss.Width(title) - lipgloss.Width(info) - 4
	if gap < 1 {
		gap = 1
	}
	return style.Render(title + strings.Repeat(" ", gap) + info)
}

func (m OutreachModel) renderTabs() string {
	var tabs []string
	var underParts []string

	for i, tab := range outreachTabs {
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

func (m OutreachModel) countForFilter(filter string) int {
	count := 0
	for _, e := range m.entries {
		switch filter {
		case filterOutAll:
			count++
		case filterOutDead:
			if e.Status == "no_response" || e.Status == "rejected" || e.Status == "discarded" {
				count++
			}
		default:
			if e.Status == filter {
				count++
			}
		}
	}
	return count
}

func (m OutreachModel) renderColumnHeader() string {
	numW, dateW, companyW := 4, 10, 18
	titleMaxW := 32
	leftEnd := 1 + numW + 1 + dateW + 1 + companyW // = 35
	titleStartX := m.width - 4 - 2 - titleMaxW
	middleW := titleStartX - leftEnd
	middleContentW := middleW - 4
	if middleContentW < 15 {
		middleContentW = 15
	}
	contactW := middleContentW * 50 / 100
	channelW := middleContentW * 20 / 100
	statusW := middleContentW - contactW - channelW

	h := lipgloss.NewStyle().Foreground(m.theme.Subtext).Bold(true)
	cell := func(label string, width int) string {
		return h.Width(width).Render(truncateRunes(label, width))
	}

	numH := cell("#", numW)
	dateH := cell("DATE", dateW)
	companyH := cell("COMPANY", companyW)
	contactH := cell("CONTACT", contactW)
	channelH := cell("CHANNEL", channelW)
	statusH := cell("STATUS", statusW)
	titleH := h.Width(titleMaxW).Align(lipgloss.Right).Render("TITLE")

	line := " " + numH + " " + dateH + " " + companyH + contactH + "  " + channelH + "  " + statusH + titleH

	padStyle := lipgloss.NewStyle().Padding(0, 2)
	return padStyle.Render(line)
}

func (m OutreachModel) renderMetrics() string {
	style := lipgloss.NewStyle().Background(m.theme.Surface).Width(m.width).Padding(0, 2)
	var parts []string
	statusColors := m.statusColorMap()

	for _, status := range outreachStatusGroupOrder {
		count, ok := m.metrics.ByStatus[status]
		if !ok || count == 0 {
			continue
		}
		color := statusColors[status]
		s := lipgloss.NewStyle().Foreground(color)
		parts = append(parts, s.Render(fmt.Sprintf("%s:%d", data.StatusLabelOutreach(status), count)))
	}

	return style.Render(strings.Join(parts, "  "))
}

func (m OutreachModel) statusColorMap() map[string]lipgloss.Color {
	return map[string]lipgloss.Color{
		"meeting":     m.theme.Green,
		"responded":   m.theme.Sky,
		"opened":      m.theme.Blue,
		"sent":        m.theme.Text,
		"no_response": m.theme.Yellow,
		"rejected":    m.theme.Red,
		"discarded":   m.theme.Subtext,
	}
}

func (m OutreachModel) renderSortBar() string {
	style := lipgloss.NewStyle().Foreground(m.theme.Subtext).Width(m.width).Padding(0, 2)
	sortLabel := fmt.Sprintf("[Sort: %s]", m.sortMode)
	viewLabel := fmt.Sprintf("[View: %s]", m.viewMode)
	count := fmt.Sprintf("%d shown", len(m.filtered))
	return style.Render(fmt.Sprintf("%s  %s  %s", sortLabel, viewLabel, count))
}

func (m OutreachModel) renderBody() string {
	if len(m.filtered) == 0 {
		emptyStyle := lipgloss.NewStyle().Foreground(m.theme.Subtext).Padding(1, 2)
		return emptyStyle.Render("No outreach entries match this filter")
	}

	var lines []string
	prevStatus := ""
	padStyle := lipgloss.NewStyle().Padding(0, 2)

	for i, e := range m.filtered {
		if m.viewMode == "grouped" && e.Status != prevStatus {
			count := m.countByStatus(e.Status)
			headerStyle := lipgloss.NewStyle().Bold(true).Foreground(m.theme.Subtext)
			suffix := fmt.Sprintf(" (%d) ", count)
		fillW := max(0, m.width-7-len(suffix)-len(data.StatusLabelOutreach(e.Status)))
		lines = append(lines, padStyle.Render(
			headerStyle.Render(fmt.Sprintf("── %s (%d) %s",
				strings.ToUpper(data.StatusLabelOutreach(e.Status)), count,
				strings.Repeat("─", fillW))),
		))
			prevStatus = e.Status
		}

		selected := i == m.cursor
		lines = append(lines, m.renderEntryLines(e, selected)...)
	}

	return strings.Join(lines, "\n")
}

func (m OutreachModel) entryTotalLines(idx int) int {
	if idx < 0 || idx >= len(m.filtered) {
		return 1
	}
	n := 1
	if strings.TrimSpace(m.filtered[idx].Notes) != "" {
		n += len(wordWrap(m.filtered[idx].Notes, m.width-10))
	}
	return n
}

func (m OutreachModel) renderEntryLines(e model.OutreachEntry, selected bool) []string {
	padStyle := lipgloss.NewStyle().Padding(0, 2)
	selStyle := lipgloss.NewStyle().Background(m.theme.Overlay)
	renderSel := func(text string) string {
		if selected {
			return selStyle.Render(text)
		}
		return text
	}

	// Fixed left: # Date Company
	numW, dateW, companyW := 4, 10, 18
	numText := lipgloss.NewStyle().Foreground(m.theme.Blue).Bold(true).Width(numW).Render(truncateRunes(fmt.Sprintf("#%d", e.Number), numW))
	dateText := lipgloss.NewStyle().Foreground(m.theme.Subtext).Width(dateW).Render(truncateRunes(e.Date, dateW))
	companyText := lipgloss.NewStyle().Foreground(m.theme.Text).Width(companyW).Render(truncateRunes(e.Company, companyW))
	left := " " + numText + " " + dateText + " " + companyText
	leftEnd := 1 + numW + 1 + dateW + 1 + companyW // = 35

	// Title: right-indented
	titleMaxW := 32
	titleRaw := truncateRunes(e.Title, titleMaxW)
	titleStyle := lipgloss.NewStyle().Width(titleMaxW).Align(lipgloss.Right).Foreground(m.theme.Subtext)
	titleText := titleStyle.Render(titleRaw)
	titleStartX := m.width - 4 - 2 - titleMaxW // padStyle(4) + right margin(2) + titleWidth

	// Middle: Contact, Channel, Status
	middleW := titleStartX - leftEnd
	middleContentW := middleW - 4 // 2 gaps of 2 between 3 columns
	if middleContentW < 15 {
		middleContentW = 15
	}
	contactW := middleContentW * 50 / 100
	channelW := middleContentW * 20 / 100
	statusW := middleContentW - contactW - channelW

	contactStyle := lipgloss.NewStyle().Foreground(m.theme.Text).Width(contactW)
	channelStyle := lipgloss.NewStyle().Foreground(m.theme.Yellow).Width(channelW)
	statusStyle := lipgloss.NewStyle().Foreground(m.statusColorMap()[e.Status]).Width(statusW)

	contactText := contactStyle.Render(truncateRunes(stripMarkdownLink(e.Contact), contactW))
	channelText := channelStyle.Render(truncateRunes(e.Channel, channelW))
	statusText := statusStyle.Render(data.StatusLabelOutreach(e.Status))

	middle := contactText + "  " + channelText + "  " + statusText

	line1 := left + middle + titleText

	notesStyle := lipgloss.NewStyle().Foreground(m.theme.Subtext).Italic(true)
	notesContent := strings.TrimSpace(e.Notes)

	var out []string
	out = append(out, padStyle.Render(renderSel(line1)))

	if notesContent == "" {
		out = append(out, padStyle.Render(renderSel("   "+notesStyle.Render("No notes"))))
	} else {
		for _, nl := range wordWrap(notesContent, m.width-10) {
			out = append(out, padStyle.Render(renderSel("   "+notesStyle.Render(nl))))
		}
	}
	return out
}

// stripMarkdownLink returns just the label from "[label](url)" format.
func stripMarkdownLink(s string) string {
	if !strings.Contains(s, "](") {
		return s
	}
	start := strings.Index(s, "[")
	end := strings.Index(s, "](")
	if start == -1 || end == -1 || end <= start {
		return s
	}
	return s[start+1 : end]
}

// parseMarkdownLink extracts label and URL from "[label](url)" format.
func parseMarkdownLink(s string) (label, url string) {
	start := strings.Index(s, "[")
	end := strings.Index(s, "](")
	if start == -1 || end == -1 || end <= start {
		return s, ""
	}
	label = s[start+1 : end]
	rest := s[end+2:]
	closeParen := strings.Index(rest, ")")
	if closeParen == -1 {
		return s, ""
	}
	url = rest[:closeParen]
	return
}

func (m OutreachModel) renderPreview() string {
	e, ok := m.CurrentEntry()
	if !ok {
		return ""
	}

	padStyle := lipgloss.NewStyle().Padding(0, 2)
	divider := lipgloss.NewStyle().Foreground(m.theme.Overlay)

	var lines []string
	lines = append(lines, padStyle.Render(divider.Render(strings.Repeat("─", m.width-4))))

	labelStyle := lipgloss.NewStyle().Foreground(m.theme.Sky).Bold(true)
	valueStyle := lipgloss.NewStyle().Foreground(m.theme.Text)
	dimStyle := lipgloss.NewStyle().Foreground(m.theme.Subtext)

	if e.Contact != "" {
		contactLabel, contactURL := parseMarkdownLink(e.Contact)
		lines = append(lines, padStyle.Render(labelStyle.Render("Contact: ") + valueStyle.Render(contactLabel)))
		if contactURL != "" {
			lines = append(lines, padStyle.Render(dimStyle.Render("  URL: ") + valueStyle.Render(contactURL)))
		}
	}
	if e.Summary != "" {
		lines = append(lines, padStyle.Render(labelStyle.Render("Summary: ") + valueStyle.Render(truncateRunes(e.Summary, m.width-14))))
	}
	if e.Response != "" && e.Response != "—" {
		lines = append(lines, padStyle.Render(labelStyle.Render("Response: ") + valueStyle.Render(e.Response)))
	}
	if e.NextFU != "" {
		lines = append(lines, padStyle.Render(labelStyle.Render("Next FU: ") + valueStyle.Render(e.NextFU)))
	}
	if e.Notes != "" {
		for _, nl := range wordWrap(e.Notes, m.width-10) {
			lines = append(lines, padStyle.Render(dimStyle.Render(nl)))
		}
	}

	return strings.Join(lines, "\n")
}

func (m OutreachModel) renderStatusPicker() string {
	if !m.statusPicker {
		return ""
	}

	padStyle := lipgloss.NewStyle().Padding(0, 2)
	selBg := lipgloss.NewStyle().Background(m.theme.Overlay)
	selFg := lipgloss.NewStyle().Foreground(m.theme.Text).Bold(true)
	normalStyle := lipgloss.NewStyle().Foreground(m.theme.Subtext)
	headerStyle := lipgloss.NewStyle().Foreground(m.theme.Sky).Bold(true)

	var lines []string
	lines = append(lines, padStyle.Render(headerStyle.Render("── Set Status ───────────────────────────────────────────────")))

	for i, opt := range outreachStatusOptions {
		prefix := "  "
		if i == m.statusCursor {
			prefix = "▸ "
		}
		text := prefix + opt
		if i == m.statusCursor {
			lines = append(lines, padStyle.Render(selBg.Render(selFg.Render(text))))
		} else {
			lines = append(lines, padStyle.Render(normalStyle.Render(text)))
		}
	}

	return strings.Join(lines, "\n")
}

func (m OutreachModel) renderHelp() string {
	style := lipgloss.NewStyle().Foreground(m.theme.Subtext).Background(m.theme.Surface).Width(m.width).Padding(0, 1)
	keyStyle := lipgloss.NewStyle().Bold(true).Foreground(m.theme.Text)
	descStyle := lipgloss.NewStyle().Foreground(m.theme.Subtext)

	if m.statusPicker {
		return style.Render(
			keyStyle.Render("↑↓/jk") + descStyle.Render(" navigate  ") +
				keyStyle.Render("Enter") + descStyle.Render(" select  ") +
				keyStyle.Render("Esc") + descStyle.Render(" cancel"))
	}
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
		keyStyle.Render("s") + descStyle.Render(" sort  ") +
		keyStyle.Render("v") + descStyle.Render(" view  ") +
		keyStyle.Render("c") + descStyle.Render(" status  ") +
		keyStyle.Render("F") + descStyle.Render(" followup  ") +
		keyStyle.Render("p") + descStyle.Render(" progress  ") +
		keyStyle.Render("m") + descStyle.Render(" cycle  ") +
		keyStyle.Render("q") + descStyle.Render(" quit")

	gap := m.width - lipgloss.Width(keys) - lipgloss.Width(brand) - 2
	if gap < 1 {
		gap = 1
	}

	return style.Render(keys + strings.Repeat(" ", gap) + brand)
}

func (m OutreachModel) countByStatus(status string) int {
	count := 0
	for _, e := range m.filtered {
		if e.Status == status {
			count++
		}
	}
	return count
}

// max returns the larger of x or y.
func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}

// wordWrap wraps text to lines of at most maxWidth runes by splitting on word boundaries.
func wordWrap(text string, maxWidth int) []string {
	if text == "" || maxWidth < 1 {
		return nil
	}
	words := strings.Fields(text)
	if len(words) == 0 {
		return nil
	}
	var lines []string
	current := words[0]
	for _, word := range words[1:] {
		if len(current)+1+len(word) <= maxWidth {
			current += " " + word
		} else {
			lines = append(lines, current)
			current = word
		}
	}
	lines = append(lines, current)
	return lines
}

