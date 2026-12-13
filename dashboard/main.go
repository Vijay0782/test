package main

import (
	"flag"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/santifer/career-ops/dashboard/internal/data"
	"github.com/santifer/career-ops/dashboard/internal/model"
	"github.com/santifer/career-ops/dashboard/internal/theme"
	"github.com/santifer/career-ops/dashboard/internal/ui/screens"
)

type viewState int

const (
	viewPipeline viewState = iota
	viewReport
	viewProgress
	viewOutreach
	viewOutreachProgress
	viewGithub
)

var viewCycle = []viewState{viewPipeline, viewOutreach, viewGithub}

func nextView(v viewState) viewState {
	for i, s := range viewCycle {
		if s == v {
			return viewCycle[(i+1)%len(viewCycle)]
		}
	}
	return viewPipeline
}

func prevView(v viewState) viewState {
	for i, s := range viewCycle {
		if s == v {
			prev := i - 1
		if prev < 0 {
			prev = len(viewCycle) - 1
		}
		return viewCycle[prev]
		}
	}
	return viewGithub
}

type appModel struct {
	pipeline        screens.PipelineModel
	viewer          screens.ViewerModel
	progress        screens.ProgressModel
	outreach        screens.OutreachModel
	outreachProg    screens.OutreachProgressModel
	github          screens.GitHubModel
	state           viewState
	prevState       viewState
	careerOpsPath   string
	theme           theme.Theme
	progressMetrics model.ProgressMetrics
	outreachEntries []model.OutreachEntry
	githubReports   []model.GitHubReport
}

func (m *appModel) reloadPipelineData() {
	apps := data.ParseApplications(m.careerOpsPath)
	metrics := data.ComputeMetrics(apps)
	m.progressMetrics = data.ComputeProgressMetrics(apps)
	m.pipeline = m.pipeline.WithReloadedData(apps, metrics)
}

func (m *appModel) reloadOutreachData() {
	m.outreachEntries = data.ParseOutreach(m.careerOpsPath)
	outreachMetrics := data.ComputeOutreachMetrics(m.outreachEntries)
	m.outreach = m.outreach.WithReloadedData(m.outreachEntries, outreachMetrics)
}

func (m *appModel) reloadGithubData() {
	m.githubReports = data.ParseGitHubReports(m.careerOpsPath)
	githubMetrics := data.ComputeGitHubMetrics(m.githubReports)
	rel := m.github.WithReloadedData(m.githubReports, githubMetrics)
	m.github = *rel
}

func (m appModel) Init() tea.Cmd {
	return nil
}

func (m appModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.pipeline.Resize(msg.Width, msg.Height)
		m.outreach.Resize(msg.Width, msg.Height)
		m.github.Resize(msg.Width, msg.Height)
		switch m.state {
		case viewReport:
			m.viewer.Resize(msg.Width, msg.Height)
		case viewProgress:
			m.progress.Resize(msg.Width, msg.Height)
		case viewOutreachProgress:
			m.outreachProg.Resize(msg.Width, msg.Height)
		}
		pm, cmd := m.pipeline.Update(msg)
		m.pipeline = pm
		return m, cmd

	case tea.KeyMsg:
		switch msg.String() {
		case "m":
			m.state = nextView(m.state)
			return m, nil
		case "1":
			m.state = viewPipeline
			return m, nil
		case "2":
			m.state = viewOutreach
			return m, nil
		case "3":
			m.state = viewGithub
			return m, nil
		}
		// Fall through: dispatch to active screen
		return m.dispatchKeyMsg(msg)

	case screens.PipelineClosedMsg:
		return m, tea.Quit

	case screens.PipelineLoadReportMsg:
		archetype, tldr, remote, comp := data.LoadReportSummary(msg.CareerOpsPath, msg.ReportPath)
		m.pipeline.EnrichReport(msg.ReportPath, archetype, tldr, remote, comp)
		return m, nil

	case screens.PipelineUpdateStatusMsg:
		err := data.UpdateApplicationStatus(msg.CareerOpsPath, msg.App, msg.NewStatus)
		if err != nil {
			fmt.Fprintf(os.Stderr, "WARN: status update failed: %v\n", err)
		}
		m.reloadPipelineData()
		return m, nil

	case screens.PipelineRefreshMsg:
		m.reloadPipelineData()
		return m, nil

	case screens.PipelineOpenReportMsg:
		m.prevState = viewPipeline
		m.viewer = screens.NewViewerModel(
			m.theme,
			msg.Path, msg.Title,
			m.pipeline.Width(), m.pipeline.Height(),
		)
		m.state = viewReport
		return m, nil

	case screens.GitHubOpenReportMsg:
		m.prevState = viewGithub
		m.viewer = screens.NewViewerModel(
			m.theme,
			msg.Path, msg.Title,
			m.github.Width(), m.github.Height(),
		)
		m.state = viewReport
		return m, nil

	case screens.ViewerClosedMsg:
		m.state = m.prevState
		return m, nil

	case screens.PipelineOpenProgressMsg:
		m.progress = screens.NewProgressModel(
			theme.NewTheme("catppuccin-mocha"),
			m.progressMetrics,
			m.pipeline.Width(), m.pipeline.Height(),
		)
		m.state = viewProgress
		return m, nil

	case screens.ProgressClosedMsg:
		m.state = viewPipeline
		return m, nil

	case screens.OutreachClosedMsg:
		m.state = viewPipeline
		return m, nil

	case screens.OutreachOpenProgressMsg:
		entries := data.ParseOutreach(m.careerOpsPath)
		metrics := data.ComputeOutreachMetrics(entries)
		m.outreachProg = screens.NewOutreachProgressModel(
			theme.NewTheme("catppuccin-mocha"),
			entries, metrics,
			m.outreach.Width(), m.outreach.Height(),
		)
		m.state = viewOutreachProgress
		return m, nil

	case screens.OutreachProgressClosedMsg:
		m.state = viewOutreach
		return m, nil

	case screens.OutreachUpdateStatusMsg:
		err := data.UpdateOutreachStatus(msg.CareerOpsPath, msg.Entry, msg.NewStatus)
		if err != nil {
			fmt.Fprintf(os.Stderr, "WARN: outreach status update failed: %v\n", err)
		}
		m.reloadOutreachData()
		return m, nil

	case screens.OutreachFollowupMsg:
		entry, err := data.RecordOutreachFollowup(msg.CareerOpsPath, msg.Entry, time.Now())
		if err != nil {
			fmt.Fprintf(os.Stderr, "WARN: follow-up record failed: %v\n", err)
		}
		_ = entry
		m.reloadOutreachData()
		return m, nil

	case screens.GitHubClosedMsg:
		m.state = viewPipeline
		return m, nil

	case screens.PipelineOpenURLMsg:
		url := msg.URL
		return m, func() tea.Msg {
			var cmd *exec.Cmd
			switch runtime.GOOS {
			case "darwin":
				cmd = exec.Command("open", url)
			case "linux":
				cmd = exec.Command("xdg-open", url)
			case "windows":
				cmd = exec.Command("cmd", "/c", "start", "", url)
			default:
				cmd = exec.Command("xdg-open", url)
			}
			_ = cmd.Run()
			return nil
		}

	default:
		return m.dispatchMsg(msg)
	}
}

func (m appModel) dispatchKeyMsg(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch m.state {
	case viewPipeline:
		pm, cmd := m.pipeline.Update(msg)
		m.pipeline = pm
		return m, cmd
	case viewOutreach:
		om, cmd := m.outreach.Update(msg)
		m.outreach = om
		return m, cmd
	case viewGithub:
		gm, cmd := m.github.Update(msg)
		m.github = gm
		return m, cmd
	case viewReport:
		vm, cmd := m.viewer.Update(msg)
		m.viewer = vm
		return m, cmd
	case viewProgress:
		pg, cmd := m.progress.Update(msg)
		m.progress = pg
		return m, cmd
	case viewOutreachProgress:
		op, cmd := m.outreachProg.Update(msg)
		m.outreachProg = op
		return m, cmd
	default:
		return m, nil
	}
}

func (m appModel) dispatchMsg(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch m.state {
	case viewPipeline:
		pm, cmd := m.pipeline.Update(msg)
		m.pipeline = pm
		return m, cmd
	case viewOutreach:
		om, cmd := m.outreach.Update(msg)
		m.outreach = om
		return m, cmd
	case viewGithub:
		gm, cmd := m.github.Update(msg)
		m.github = gm
		return m, cmd
	case viewReport:
		vm, cmd := m.viewer.Update(msg)
		m.viewer = vm
		return m, cmd
	case viewProgress:
		pg, cmd := m.progress.Update(msg)
		m.progress = pg
		return m, cmd
	case viewOutreachProgress:
		op, cmd := m.outreachProg.Update(msg)
		m.outreachProg = op
		return m, cmd
	default:
		return m, nil
	}
}

func (m appModel) View() string {
	switch m.state {
	case viewPipeline:
		return m.pipeline.View()
	case viewReport:
		return m.viewer.View()
	case viewProgress:
		return m.progress.View()
	case viewOutreach:
		return m.outreach.View()
	case viewOutreachProgress:
		return m.outreachProg.View()
	case viewGithub:
		return m.github.View()
	default:
		return m.pipeline.View()
	}
}

func main() {
	pathFlag := flag.String("path", ".", "Path to career-ops directory")
	flag.Parse()

	careerOpsPath := *pathFlag

	// Load applications
	apps := data.ParseApplications(careerOpsPath)
	if apps == nil {
		fmt.Fprintf(os.Stderr, "Error: could not find applications.md in %s or %s/data/\n", careerOpsPath, careerOpsPath)
		os.Exit(1)
	}

	// Compute metrics
	metrics := data.ComputeMetrics(apps)
	progressMetrics := data.ComputeProgressMetrics(apps)

	// Batch-load all report summaries
	t := theme.NewTheme("auto")
	pm := screens.NewPipelineModel(t, apps, metrics, careerOpsPath, 120, 40)

	for _, app := range apps {
		if app.ReportPath == "" {
			continue
		}
		archetype, tldr, remote, comp := data.LoadReportSummary(careerOpsPath, app.ReportPath)
		if archetype != "" || tldr != "" || remote != "" || comp != "" {
			pm.EnrichReport(app.ReportPath, archetype, tldr, remote, comp)
		}
	}

	// Load outreach
	outreachEntries := data.ParseOutreach(careerOpsPath)
	outreachMetrics := data.ComputeOutreachMetrics(outreachEntries)

	// Load GitHub reports
	githubReports := data.ParseGitHubReports(careerOpsPath)
	githubMetrics := data.ComputeGitHubMetrics(githubReports)

	m := appModel{
		pipeline:        pm,
		careerOpsPath:   careerOpsPath,
		theme:           t,
		progressMetrics: progressMetrics,
		outreach:        screens.NewOutreachModel(t, outreachEntries, outreachMetrics, 120, 40, careerOpsPath),
		github:          screens.NewGitHubModel(t, githubReports, githubMetrics, 120, 40, careerOpsPath),
		outreachEntries: outreachEntries,
		githubReports:   githubReports,
	}

	p := tea.NewProgram(m, tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}
