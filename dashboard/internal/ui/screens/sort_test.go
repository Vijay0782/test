package screens

import (
	"testing"

	"github.com/santifer/career-ops/dashboard/internal/model"
	"github.com/santifer/career-ops/dashboard/internal/theme"
)

func TestSortCycleIncludesLastContact(t *testing.T) {
	found := false
	for _, s := range sortCycle {
		if s == sortLast {
			found = true
		}
	}
	if !found {
		t.Errorf("sort cycle is missing %q", sortLast)
	}
}

func TestSortByLastContact(t *testing.T) {
	apps := []model.CareerApplication{
		{Company: "Early", Status: "Applied", LastContact: "2026-06-01"},
		{Company: "None", Status: "Applied", LastContact: ""},
		{Company: "Late", Status: "Applied", LastContact: "2026-06-05"},
		{Company: "Mid", Status: "Applied", LastContact: "2026-06-03"},
	}

	pm := NewPipelineModel(theme.NewTheme("catppuccin-mocha"), apps, model.PipelineMetrics{Total: len(apps)}, "..", 120, 40)
	pm.viewMode = "flat"

	pm.sortMode = sortLast
	pm.applyFilterAndSort()
	if pm.filtered[0].Company != "Late" || pm.filtered[len(pm.filtered)-1].Company != "None" {
		t.Fatalf("last-contact sort: expected Late first and None last, got %s..%s",
			pm.filtered[0].Company, pm.filtered[len(pm.filtered)-1].Company)
	}
}
