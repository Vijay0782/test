package data

import (
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/santifer/career-ops/dashboard/internal/model"
)

// reportFileRe matches "NNN-slug-YYYY-MM-DD.md" in file names.
var reportFileRe = regexp.MustCompile(`^(\d{3})-(.+)-(\d{4}-\d{2}-\d{2})\.md$`)

// firstHeadingRe extracts the first markdown heading from content.
var firstHeadingRe = regexp.MustCompile(`(?m)^# (.+)$`)

// ParseGitHubReports scans data/cache/github/{users,repo,org}/ for report files.
func ParseGitHubReports(careerOpsPath string) []model.GitHubReport {
	baseDir := filepath.Join(careerOpsPath, "data", "cache", "github")
	subdirs := []string{"users", "repo", "org"}

	var reports []model.GitHubReport

	for _, sub := range subdirs {
		dir := filepath.Join(baseDir, sub)
		entries, err := os.ReadDir(dir)
		if err != nil {
			continue
		}

		for _, entry := range entries {
			if entry.IsDir() {
				continue
			}
			name := entry.Name()
			if !strings.HasSuffix(name, ".md") {
				continue
			}

			m := reportFileRe.FindStringSubmatch(name)
			if m == nil {
				continue
			}

			num, _ := strconv.Atoi(m[1])
			slug := m[2]
			date := m[3]

			fullPath := filepath.Join(dir, name)
			title := extractReportTitle(fullPath, slug, sub)

			reports = append(reports, model.GitHubReport{
				Number: num,
				Slug:   slug,
				Date:   date,
				Type:   sub,
				Path:   fullPath,
				Title:  title,
			})
		}
	}

	// Sort by date descending, then by number descending
	sort.SliceStable(reports, func(i, j int) bool {
		if reports[i].Date != reports[j].Date {
			return reports[i].Date > reports[j].Date
		}
		return reports[i].Number > reports[j].Number
	})

	return reports
}

// ComputeGitHubMetrics calculates aggregate metrics from GitHub reports.
func ComputeGitHubMetrics(reports []model.GitHubReport) model.GitHubMetrics {
	m := model.GitHubMetrics{
		Total:  len(reports),
		ByType: make(map[string]int),
	}

	for _, r := range reports {
		m.ByType[r.Type]++
	}

	return m
}

// FilterGitHubReportsByType filters reports by their type subdirectory.
func FilterGitHubReportsByType(reports []model.GitHubReport, reportType string) []model.GitHubReport {
	if reportType == "all" {
		return reports
	}
	var filtered []model.GitHubReport
	for _, r := range reports {
		if r.Type == reportType {
			filtered = append(filtered, r)
		}
	}
	return filtered
}

// SearchGitHubReports filters reports whose title or slug matches the query.
func SearchGitHubReports(reports []model.GitHubReport, query string) []model.GitHubReport {
	if query == "" {
		return reports
	}
	q := strings.ToLower(query)
	var filtered []model.GitHubReport
	for _, r := range reports {
		if strings.Contains(strings.ToLower(r.Title), q) ||
			strings.Contains(strings.ToLower(r.Slug), q) ||
			strings.Contains(strings.ToLower(r.Type), q) {
			filtered = append(filtered, r)
		}
	}
	return filtered
}

func extractReportTitle(fullPath, slug, reportType string) string {
	content, err := os.ReadFile(fullPath)
	if err != nil {
		return defaultTitle(slug, reportType)
	}

	m := firstHeadingRe.FindSubmatch(content)
	if m != nil {
		return string(m[1])
	}

	return defaultTitle(slug, reportType)
}

func defaultTitle(slug, reportType string) string {
	switch reportType {
	case "users":
		return slug
	case "repo":
		return slug
	case "org":
		return slug
	default:
		return slug
	}
}
