package model

// GitHubReport represents a single GitHub analysis report from data/cache/github/{users,repo,org}/.
type GitHubReport struct {
	Number int    // sequential per-directory
	Slug   string // e.g., "ri5hii", "ri5hii-machina"
	Date   string // YYYY-MM-DD
	Type   string // "users", "repo", "org"
	Path   string // full path relative to career-ops root
	Title  string // first heading from the report
}

// GitHubMetrics holds aggregate stats for the GitHub reports dashboard.
type GitHubMetrics struct {
	Total     int
	ByType    map[string]int // "users", "repo", "org"
	Latest    string         // date of most recent report
	Oldest    string         // date of oldest report
}
