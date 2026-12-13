package data

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/santifer/career-ops/dashboard/internal/model"
)

// ParseOutreach reads data/trackers/outreach.md and returns parsed outreach entries.
func ParseOutreach(careerOpsPath string) []model.OutreachEntry {
	filePath := filepath.Join(careerOpsPath, "data", "trackers", "outreach.md")
	content, err := os.ReadFile(filePath)
	if err != nil {
		return nil
	}

	lines := strings.Split(string(content), "\n")
	var entries []model.OutreachEntry

	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" || !strings.HasPrefix(line, "|") {
			continue
		}
		if strings.HasPrefix(line, "| #") || strings.HasPrefix(line, "|---") || strings.HasPrefix(line, "# ") {
			continue
		}

		parts := strings.Split(line, "|")
		if len(parts) < 11 {
			continue
		}

		cells := make([]string, len(parts))
		for i, p := range parts {
			cells[i] = strings.TrimSpace(p)
		}

		num, _ := strconv.Atoi(cells[1])
		if num == 0 {
			continue
		}

		entries = append(entries, model.OutreachEntry{
			Number:    num,
			Date:      cells[2],
			Company:   cells[3],
			Contact:   cells[4],
			Title:     cells[5],
			Channel:   cells[6],
			Summary:   cells[7],
			RawStatus: cells[8],
			Status:    NormalizeOutreachStatus(cells[8]),
			Response:  cells[9],
			NextFU:    cells[10],
			Notes:     safeCell(cells, 11),
		})
	}

	return entries
}

func safeCell(cells []string, idx int) string {
	if idx < len(cells) {
		return strings.TrimSpace(cells[idx])
	}
	return ""
}

// NormalizeOutreachStatus maps raw status text to canonical form.
func NormalizeOutreachStatus(raw string) string {
	s := strings.TrimSpace(strings.ToLower(raw))
	switch {
	case s == "sent", s == "sent":
		return "sent"
	case s == "opened", s == "read":
		return "opened"
	case s == "responded", s == "replied":
		return "responded"
	case s == "meeting", s == "scheduled":
		return "meeting"
	case s == "rejected":
		return "rejected"
	case s == "no response", s == "no_response":
		return "no_response"
	case s == "discarded", s == "dead":
		return "discarded"
	default:
		return s
	}
}

// normalizeOutreachStatus is an alias for consistency checks.
func normalizeOutreachStatus(raw string) string { return NormalizeOutreachStatus(raw) }

// ComputeOutreachMetrics calculates aggregate metrics from outreach entries.
func ComputeOutreachMetrics(entries []model.OutreachEntry) model.OutreachMetrics {
	m := model.OutreachMetrics{
		ByStatus:  make(map[string]int),
		ByChannel: make(map[string]int),
		Total:     len(entries),
	}

	for _, e := range entries {
		m.ByStatus[e.Status]++
		if e.Channel != "" {
			m.ByChannel[e.Channel]++
		}
		if e.Status == "sent" || e.Status == "opened" || e.Status == "responded" || e.Status == "meeting" {
			m.SentCount++
		}
		if e.Status == "responded" {
			m.RepliedCount++
		}
		if e.Status == "meeting" {
			m.MeetingCount++
		}
	}

	if m.SentCount > 0 {
		totalReplies := m.RepliedCount + m.MeetingCount
		m.ResponseRate = float64(totalReplies) / float64(m.SentCount) * 100
	}

	return m
}

// StatusPriorityOutreach returns the sort priority for an outreach status.
func StatusPriorityOutreach(status string) int {
	switch status {
	case "meeting":
		return 0
	case "responded":
		return 1
	case "opened":
		return 2
	case "sent":
		return 3
	case "no_response":
		return 4
	case "rejected":
		return 5
	case "discarded":
		return 6
	default:
		return 7
	}
}

// StatusLabelOutreach returns a display label for an outreach status.
func StatusLabelOutreach(status string) string {
	switch status {
	case "sent":
		return "Sent"
	case "opened":
		return "Opened"
	case "responded":
		return "Responded"
	case "meeting":
		return "Meeting"
	case "rejected":
		return "Rejected"
	case "no_response":
		return "No Response"
	case "discarded":
		return "Discarded"
	default:
		return status
	}
}

// StatusGroupOrderOutreach defines display order for grouped view.
var StatusGroupOrderOutreach = []string{"meeting", "responded", "opened", "sent", "no_response", "rejected", "discarded"}

// filterOutreachByStatus filters entries by normalized status.
func filterOutreachByStatus(entries []model.OutreachEntry, status string) []model.OutreachEntry {
	var filtered []model.OutreachEntry
	for _, e := range entries {
		switch status {
		case "all":
			filtered = append(filtered, e)
		case "active":
			if e.Status == "sent" || e.Status == "opened" || e.Status == "responded" {
				filtered = append(filtered, e)
			}
		case "dead":
			if e.Status == "no_response" || e.Status == "rejected" || e.Status == "discarded" {
				filtered = append(filtered, e)
			}
		default:
			if e.Status == status {
				filtered = append(filtered, e)
			}
		}
	}
	return filtered
}

// SortOutreachEntriesAlias sorts outreach entries in place (exported for screens).
func SortOutreachEntriesAlias(entries []model.OutreachEntry, sortMode string) {
	sort.SliceStable(entries, func(i, j int) bool {
		switch sortMode {
		case "date":
			return entries[i].Date > entries[j].Date
		case "company":
			return strings.ToLower(entries[i].Company) < strings.ToLower(entries[j].Company)
		case "status":
			return StatusPriorityOutreach(entries[i].Status) < StatusPriorityOutreach(entries[j].Status)
		default:
			return entries[i].Number > entries[j].Number
		}
	})
}

// chunk out the funnel computation for the progress screen
func ComputeOutreachFunnel(entries []model.OutreachEntry) []StatusCount {
	sent := 0
	opened := 0
	responded := 0
	meeting := 0

	for _, e := range entries {
		switch e.Status {
		case "sent":
			sent++
		case "opened":
			opened++
		case "responded":
			responded++
		case "meeting":
			meeting++
		}
	}

	// Each stage counts entries that reached at least that level
	totalSent := sent + opened + responded + meeting
	totalOpened := opened + responded + meeting
	totalResponded := responded + meeting

	return []StatusCount{
		{Label: "Sent", Count: totalSent},
		{Label: "Opened", Count: totalOpened},
		{Label: "Responded", Count: totalResponded},
		{Label: "Meeting", Count: meeting},
	}
}

// StatusCount is a simple label+count pair for funnel/breakdown display.
type StatusCount struct {
	Label string
	Count int
}

// UpdateOutreachStatus updates the status of an outreach entry in data/trackers/outreach.md.
func UpdateOutreachStatus(careerOpsPath string, entry model.OutreachEntry, newStatus string) error {
	filePath := filepath.Join(careerOpsPath, "data", "trackers", "outreach.md")
	content, err := os.ReadFile(filePath)
	if err != nil {
		return err
	}

	lines := strings.Split(string(content), "\n")
	found := false

	for i, line := range lines {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || !strings.HasPrefix(trimmed, "|") {
			continue
		}
		if strings.HasPrefix(trimmed, "| #") || strings.HasPrefix(trimmed, "|---") {
			continue
		}

		parts := strings.Split(trimmed, "|")
		if len(parts) < 9 {
			continue
		}

		numStr := strings.TrimSpace(parts[1])
		num, err := strconv.Atoi(numStr)
		if err != nil || num == 0 {
			continue
		}

		if num == entry.Number {
			parts[8] = " " + newStatus + " "
			lines[i] = strings.Join(parts, "|")
			found = true
			break
		}
	}

	if !found {
		return fmt.Errorf("outreach entry not found: #%d %s", entry.Number, entry.Company)
	}

	return os.WriteFile(filePath, []byte(strings.Join(lines, "\n")), 0644)
}

// followupRe matches "FU N" patterns in notes.
var followupRe = regexp.MustCompile(`(?i)FU\s+(\d+)`)

const fuCadenceFirst = 3
const fuCadenceSubsequent = 5

// RecordOutreachFollowup records a follow-up as sent: appends to Notes,
// updates Next FU, and returns the updated entry.
func RecordOutreachFollowup(careerOpsPath string, entry model.OutreachEntry, today time.Time) (model.OutreachEntry, error) {
	filePath := filepath.Join(careerOpsPath, "data", "trackers", "outreach.md")
	content, err := os.ReadFile(filePath)
	if err != nil {
		return entry, err
	}

	// Count existing follow-ups from Notes
	fuCount := 0
	matches := followupRe.FindAllStringSubmatch(entry.Notes, -1)
	for _, m := range matches {
		if len(m) > 1 {
			n, _ := strconv.Atoi(m[1])
			if n > fuCount {
				fuCount = n
			}
		}
	}
	nextNum := fuCount + 1
	todayStr := today.Format("2006-01-02")

	// Compute new Next FU
	cadence := fuCadenceFirst
	if fuCount > 0 {
		cadence = fuCadenceSubsequent
	}
	nextFUDate := today.AddDate(0, 0, cadence)
	nextFUStr := nextFUDate.Format("2006-01-02")

	// Build new Notes
	newNote := fmt.Sprintf("FU %d sent %s", nextNum, todayStr)
	newNotes := strings.TrimSpace(entry.Notes)
	if newNotes != "" {
		newNotes += "; " + newNote
	} else {
		newNotes = newNote
	}

	lines := strings.Split(string(content), "\n")
	found := false

	for i, line := range lines {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || !strings.HasPrefix(trimmed, "|") {
			continue
		}
		if strings.HasPrefix(trimmed, "| #") || strings.HasPrefix(trimmed, "|---") {
			continue
		}

		parts := strings.Split(trimmed, "|")
		if len(parts) < 12 {
			continue
		}

		numStr := strings.TrimSpace(parts[1])
		num, err := strconv.Atoi(numStr)
		if err != nil || num == 0 {
			continue
		}

		if num == entry.Number {
			parts[10] = " " + nextFUStr + " "
			parts[11] = " " + newNotes + " "
			lines[i] = strings.Join(parts, "|")
			found = true
			break
		}
	}

	if !found {
		return entry, fmt.Errorf("outreach entry not found: #%d %s", entry.Number, entry.Company)
	}

	err = os.WriteFile(filePath, []byte(strings.Join(lines, "\n")), 0644)
	if err != nil {
		return entry, err
	}

	// Return updated entry
	entry.NextFU = nextFUStr
	entry.Notes = newNotes
	return entry, nil
}
