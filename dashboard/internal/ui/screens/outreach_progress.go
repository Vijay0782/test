package screens

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/santifer/career-ops/dashboard/internal/data"
	"github.com/santifer/career-ops/dashboard/internal/model"
	"github.com/santifer/career-ops/dashboard/internal/theme"
)

// OutreachProgressClosedMsg is emitted when outreach progress is dismissed.
type OutreachProgressClosedMsg struct{}

// OutreachProgressModel implements the outreach analytics progress screen.
type OutreachProgressModel struct {
	entries      []model.OutreachEntry
	metrics      model.OutreachMetrics
	scrollOffset int
	width        int
	height       int
	theme        theme.Theme
}

func NewOutreachProgressModel(t theme.Theme, entries []model.OutreachEntry, metrics model.OutreachMetrics, width, height int) OutreachProgressModel {
	return OutreachProgressModel{
		entries: entries,
		metrics: metrics,
		width:   width,
		height:  height,
		theme:   t,
	}
}

func (m OutreachProgressModel) Init() tea.Cmd { return nil }

func (m *OutreachProgressModel) Resize(width, height int) {
	m.width = width
	m.height = height
}

func (m OutreachProgressModel) Update(msg tea.Msg) (OutreachProgressModel, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "q", "esc":
			return m, func() tea.Msg { return OutreachProgressClosedMsg{} }
		case "down", "j":
			m.scrollOffset++
		case "up", "k":
			if m.scrollOffset > 0 {
				m.scrollOffset--
			}
		case "pgdown", "ctrl+d":
			m.scrollOffset += m.height / 2
		case "pgup", "ctrl+u":
			m.scrollOffset -= m.height / 2
			if m.scrollOffset < 0 {
				m.scrollOffset = 0
			}
		}
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
	}
	return m, nil
}

func (m OutreachProgressModel) View() string {
	header := m.renderHeader()
	funnel := m.renderFunnel()
	channels := m.renderChannelBreakdown()
	rates := m.renderRates()
	help := m.renderHelp()

	body := lipgloss.JoinVertical(lipgloss.Left, funnel, "", channels, "", rates, "")

	bodyLines := strings.Split(body, "\n")
	offset := m.scrollOffset
	if offset >= len(bodyLines) {
		offset = len(bodyLines) - 1
	}
	if offset < 0 {
		offset = 0
	}
	if offset > 0 {
		bodyLines = bodyLines[offset:]
	}

	availHeight := m.height - 4
	if availHeight < 3 {
		availHeight = 3
	}
	if len(bodyLines) > availHeight {
		bodyLines = bodyLines[:availHeight]
	}
	body = strings.Join(bodyLines, "\n")

	return lipgloss.JoinVertical(lipgloss.Left, header, body, help)
}

func (m OutreachProgressModel) renderHeader() string {
	style := lipgloss.NewStyle().Bold(true).Foreground(m.theme.Text).Background(m.theme.Surface).Width(m.width).Padding(0, 2)
	title := lipgloss.NewStyle().Bold(true).Foreground(m.theme.Mauve).Render("OUTREACH PROGRESS")
	right := lipgloss.NewStyle().Foreground(m.theme.Subtext)
	info := right.Render(fmt.Sprintf("%d total | %.0f%% response rate", m.metrics.Total, m.metrics.ResponseRate))
	gap := m.width - lipgloss.Width(title) - lipgloss.Width(info) - 4
	if gap < 1 {
		gap = 1
	}
	return style.Render(title + strings.Repeat(" ", gap) + info)
}

func (m OutreachProgressModel) renderFunnel() string {
	padStyle := lipgloss.NewStyle().Padding(0, 2)
	sectionTitle := lipgloss.NewStyle().Bold(true).Foreground(m.theme.Sky)

	var lines []string
	lines = append(lines, padStyle.Render(sectionTitle.Render("Outreach Funnel")))

	funnel := data.ComputeOutreachFunnel(m.entries)
	if len(funnel) == 0 {
		dimStyle := lipgloss.NewStyle().Foreground(m.theme.Subtext)
		lines = append(lines, padStyle.Render(dimStyle.Render("No data")))
		return strings.Join(lines, "\n")
	}

	maxCount := 0
	for _, s := range funnel {
		if s.Count > maxCount {
			maxCount = s.Count
		}
	}

	labelW := 12
	barMaxW := m.width - labelW - 20
	if barMaxW < 10 {
		barMaxW = 10
	}

	stageColors := []lipgloss.Color{m.theme.Blue, m.theme.Sky, m.theme.Green, m.theme.Peach}

	for i, stage := range funnel {
		barW := 0
		if maxCount > 0 {
			barW = stage.Count * barMaxW / maxCount
		}
		if barW < 1 && stage.Count > 0 {
			barW = 1
		}

		color := m.theme.Text
		if i < len(stageColors) {
			color = stageColors[i]
		}

		barStyle := lipgloss.NewStyle().Foreground(color)
		labelStyle := lipgloss.NewStyle().Foreground(m.theme.Text).Width(labelW)
		countStyle := lipgloss.NewStyle().Foreground(m.theme.Subtext)

		bar := barStyle.Render(strings.Repeat("█", barW))
		label := labelStyle.Render(stage.Label)
		count := countStyle.Render(fmt.Sprintf("  %d", stage.Count))

		lines = append(lines, padStyle.Render(label+bar+count))
	}

	return strings.Join(lines, "\n")
}

func (m OutreachProgressModel) renderChannelBreakdown() string {
	padStyle := lipgloss.NewStyle().Padding(0, 2)
	sectionTitle := lipgloss.NewStyle().Bold(true).Foreground(m.theme.Sky)

	var lines []string
	lines = append(lines, padStyle.Render(sectionTitle.Render("Channel Breakdown")))

	if len(m.metrics.ByChannel) == 0 {
		dimStyle := lipgloss.NewStyle().Foreground(m.theme.Subtext)
		lines = append(lines, padStyle.Render(dimStyle.Render("No data")))
		return strings.Join(lines, "\n")
	}

	maxCount := 0
	channelSlice := make([]struct {
		name  string
		count int
	}, 0, len(m.metrics.ByChannel))
	for ch, count := range m.metrics.ByChannel {
		channelSlice = append(channelSlice, struct {
			name  string
			count int
		}{ch, count})
		if count > maxCount {
			maxCount = count
		}
	}

	// Sort by count descending
	for i := 0; i < len(channelSlice); i++ {
		for j := i + 1; j < len(channelSlice); j++ {
			if channelSlice[j].count > channelSlice[i].count {
				channelSlice[i], channelSlice[j] = channelSlice[j], channelSlice[i]
			}
		}
	}

	labelW := 14
	barMaxW := m.width - labelW - 14
	if barMaxW < 10 {
		barMaxW = 10
	}

	channelColors := []lipgloss.Color{m.theme.Sky, m.theme.Green, m.theme.Yellow, m.theme.Peach, m.theme.Mauve}

	for i, ch := range channelSlice {
		barW := 0
		if maxCount > 0 {
			barW = ch.count * barMaxW / maxCount
		}
		if barW < 1 && ch.count > 0 {
			barW = 1
		}

		color := m.theme.Text
		if i < len(channelColors) {
			color = channelColors[i]
		}

		barStyle := lipgloss.NewStyle().Foreground(color)
		lblStyle := lipgloss.NewStyle().Foreground(m.theme.Text).Width(labelW)
		countStyle := lipgloss.NewStyle().Foreground(m.theme.Subtext)

		bar := barStyle.Render(strings.Repeat("█", barW))
		label := lblStyle.Render(ch.name)
		count := countStyle.Render(fmt.Sprintf("  %d", ch.count))

		lines = append(lines, padStyle.Render(label+bar+count))
	}

	return strings.Join(lines, "\n")
}

func (m OutreachProgressModel) renderRates() string {
	padStyle := lipgloss.NewStyle().Padding(0, 2)
	sectionTitle := lipgloss.NewStyle().Bold(true).Foreground(m.theme.Sky)

	var lines []string
	lines = append(lines, padStyle.Render(sectionTitle.Render("Conversion")))

	labelStyle := lipgloss.NewStyle().Foreground(m.theme.Text)
	valueStyle := lipgloss.NewStyle().Bold(true)
	sepStyle := lipgloss.NewStyle().Foreground(m.theme.Overlay)

	responseColor := m.rateColor(m.metrics.ResponseRate)

	sep := sepStyle.Render("  |  ")

	// Compute meeting rate
	meetingRate := 0.0
	if m.metrics.SentCount > 0 {
		meetingRate = float64(m.metrics.MeetingCount) / float64(m.metrics.SentCount) * 100
	}

	rates := labelStyle.Render("Response Rate: ") +
		valueStyle.Foreground(responseColor).Render(fmt.Sprintf("%.0f%%", m.metrics.ResponseRate)) +
		sep +
		labelStyle.Render("Meeting Rate: ") +
		valueStyle.Foreground(m.rateColor(meetingRate)).Render(fmt.Sprintf("%.0f%%", meetingRate)) +
		sep +
		labelStyle.Render("Sent: ") +
		valueStyle.Foreground(m.theme.Text).Render(fmt.Sprintf("%d", m.metrics.SentCount))

	lines = append(lines, padStyle.Render(rates))

	dimStyle := lipgloss.NewStyle().Foreground(m.theme.Subtext)
	activeInfo := dimStyle.Render(fmt.Sprintf(
		"%d active outreach | %d meetings booked",
		m.metrics.SentCount, m.metrics.MeetingCount,
	))
	lines = append(lines, padStyle.Render(activeInfo))

	return strings.Join(lines, "\n")
}

func (m OutreachProgressModel) renderHelp() string {
	style := lipgloss.NewStyle().Foreground(m.theme.Subtext).Background(m.theme.Surface).Width(m.width).Padding(0, 1)
	keyStyle := lipgloss.NewStyle().Bold(true).Foreground(m.theme.Text)
	descStyle := lipgloss.NewStyle().Foreground(m.theme.Subtext)
	brand := lipgloss.NewStyle().Foreground(m.theme.Overlay).Render("career-ops by santifer.io")

	keys := keyStyle.Render("↑↓") + descStyle.Render(" scroll  ") +
		keyStyle.Render("PgUp/Dn") + descStyle.Render(" page  ") +
		keyStyle.Render("Esc") + descStyle.Render(" back")

	gap := m.width - lipgloss.Width(keys) - lipgloss.Width(brand) - 2
	if gap < 1 {
		gap = 1
	}
	return style.Render(keys + strings.Repeat(" ", gap) + brand)
}

func (m OutreachProgressModel) rateColor(rate float64) lipgloss.Color {
	switch {
	case rate >= 30:
		return m.theme.Green
	case rate >= 15:
		return m.theme.Yellow
	case rate >= 5:
		return m.theme.Peach
	default:
		return m.theme.Red
	}
}
