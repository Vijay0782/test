---
name: career-ops
description: AI job search command center -- evaluate offers, generate CVs, discover leads, track applications
arguments: mode
user_invocable: true
user-invocable: true
argument-hint: "[deep | cv | letter | latex | resume | apply | batch | tracker | pipeline | training | project | interview-prep | interview | patterns | update | leadgen | compare | contact | export | github | offer | outreach]"
license: MIT
---

# career-ops -- Router

## Mode Routing

Determine the mode from `$mode`:

| Input | Mode |
|-------|------|
| (empty / no args) | `discovery` -- Show command menu |
| `help` | `discovery` -- Show command menu |
| JD text or URL (no sub-command) | **`auto-pipeline`** |
| `apply` | `apply` |
| `batch` | `batch` |
| `compare` | `compare` |
| `contact` | `contact` |
| `cv` | `cv` |
| `deep` | `deep` |
| `export` | `export` |
| `github` | `github` |
| `interview` | `interview` |
| `interview-prep` | `interview-prep` |
| `latex` | `latex` |
| `leadgen` | `leadgen` |
| `letter` | `letter` |
| `offer` | `offer` |
| `outreach` | `outreach` |
| `patterns` | `patterns` |
| `pipeline` | `pipeline` |
| `project` | `project` |
| `resume` | `resume` |
| `tracker` | `tracker` |
| `training` | `training` |
| `update` | `update` |

**Auto-pipeline detection:** If `$mode` is not a known sub-command AND contains JD text (keywords: "responsibilities", "requirements", "qualifications", "about the role", "we're looking for", company name + role) or a URL to a JD, execute `auto-pipeline`.

If `$mode` is not a sub-command AND doesn't look like a JD, show discovery.

---

## Discovery Mode (no arguments)

Show this menu:

```
career-ops -- Command Center

Available commands:
  /career-ops {JD}      → AUTO-PIPELINE: evaluate + report + PDF + tracker (paste text or URL)
  /career-ops pipeline  → Process pending URLs from inbox (data/pipeline.md)
  /career-ops offer     → Full A-G evaluation with archetype detection
  /career-ops compare   → Multi-job comparison scoring matrix
  /career-ops contact   → Outreach pipeline: discover, enrich, draft
  /career-ops deep      → Deep research prompt about company
  /career-ops interview-prep → Generate company-specific interview prep doc
  /career-ops interview    → Interactive profile/CV onboarding interview
  /career-ops cv         → Import resume PDF into cv.md (data/source-resume/resume.pdf)
  /career-ops resume     → Generate tailored resume PDF from report (output/{num}-{company}-cv.pdf)
  /career-ops letter     → Generate cover letter PDF (interactive, output/cover-letter/)
  /career-ops latex      → Export resume as LaTeX/Overleaf .tex (output/latex/)
  /career-ops training  → Evaluate course/cert against North Star
  /career-ops project   → Evaluate portfolio project idea
  /career-ops tracker   → Application status overview
  /career-ops apply     → Live application assistant (reads form + generates answers)
  /career-ops github    → GitHub profile/repo/org analysis
  /career-ops export    → Export tracker to CSV
  /career-ops batch     → Batch processing with parallel workers
  /career-ops patterns  → Analyze rejection patterns and improve targeting
  /career-ops leadgen   → Full sweep discovery: WebSearch + profile gate + liveness + pipeline append
  /career-ops outreach  → Cold outreach cadence tracker
  /career-ops update    → Update career-ops system files with diff preview + compat check

Inbox: add URLs to data/pipeline.md → /career-ops pipeline
Or paste a JD directly to run the full pipeline.
```

---

## Context Loading by Mode

After determining the mode, load the necessary files before executing:

### Modes that require `_shared.md` + their mode file:
Read `modes/_shared.md` + `modes/{mode}.md`

Applies to: `auto-pipeline`, `offer`, `apply`, `pipeline`, `batch`

### Standalone modes (only their mode file):
Read `modes/{mode}.md`

Applies to: `tracker`, `deep`, `interview-prep`, `interview`, `cv`, `letter`, `latex`, `resume`, `training`, `project`, `patterns`, `leadgen`, `compare`, `contact`, `export`, `github`, `outreach`

### Modes delegated to subagent:
For `apply` (with Playwright), `leadgen`, and `pipeline` (3+ URLs): launch as Agent with the relevant mode content injected into the subagent prompt.

```
Agent(
  subagent_type="general-purpose",
  prompt="[content of modes/_shared.md]\n\n[content of modes/{mode}.md]\n\n[invocation-specific data]",
  description="career-ops {mode}"
)
```

Execute the instructions from the loaded mode file.
