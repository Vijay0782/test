package model

// OutreachEntry represents a single cold outreach contact from data/trackers/outreach.md.
type OutreachEntry struct {
	Number  int
	Date    string
	Company string
	Contact string
	Title   string
	Channel string
	Summary string
	Status  string
	RawStatus string
	Response string
	NextFU  string
	Notes   string
}

// OutreachMetrics holds aggregate stats for the outreach dashboard.
type OutreachMetrics struct {
	Total        int
	ByStatus     map[string]int
	ByChannel    map[string]int
	ResponseRate float64
	SentCount    int
	RepliedCount int
	MeetingCount int
}
