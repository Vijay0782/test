# Mode: leadgen — Profile-Aware Lead Discovery

Find active, high-quality job leads using WebSearch, the candidate profile, dedup history, liveness checks, and direct pipeline output.

`leadgen` is now the single discovery entry point. The old zero-token scanner/provider path was removed because it did not cover the Indian internship market; discovery is driven by `search_queries` in `portals.yml` plus the profile gate below.

## Required Context

Before searching, read:
- `config/profile.yml` — target roles, compensation floor, location preferences
- `cv.md` — proof points and stack
- `portals.yml` — enabled `search_queries`
- `data/trackers/applications.md` — company+role dedup
- `data/queues/pipeline.md` — URL dedup
- `data/trackers/scan-history.tsv` — URL dedup and reposting history

## Workflow

### Step 1 — Build Profile Gate

Extract these from `config/profile.yml`:
- Target roles from `target_roles.primary`
- Archetypes from `target_roles.archetypes`
- Minimum stipend from `compensation.minimum`
- Preferred locations from `location.preferred_locations`
- Stack signals from `narrative.superpowers` and CV projects

For this profile, the default gate is:
- Role: Backend Engineer Intern, Software Engineering Intern, Backend Developer Intern, SDE Intern
- Stack: Go/Golang or Python strongly preferred
- Compensation: must be >= INR 15,000/month when visible
- Location: Remote India, Hyderabad, Bangalore/Bengaluru, Delhi/NCR, Pune, Chennai, Mumbai, Kolkata, Ahmedabad, Kochi acceptable

### Step 2 — WebSearch Discovery

For every enabled `search_queries` entry in `portals.yml`, run WebSearch. Extract:
- URL
- Company
- Job title
- Location
- Stipend/compensation if visible
- Posted date/deadline if visible
- Short snippet describing stack/responsibilities

### Step 3 — Profile Gate / Pre-score

Before liveness-checking or appending anything, estimate fit from the snippet:

| Factor | Weight | Strong signal | Weak signal |
|--------|--------|---------------|-------------|
| Archetype | 35% | Backend/SWE/SDE intern | Frontend, QA, data science, non-engineering |
| Stack | 30% | Go/Golang or Python backend | No Go/Python; frontend/mobile-only |
| Compensation | 20% | >= INR 25k/month or PPO | unpaid or < INR 15k/month |
| Location | 15% | Remote India or preferred city | forced relocation outside preferred cities |

Skip leads that fail any hard blocker:
- Unpaid or visible stipend below profile minimum
- No backend/software-engineering role signal
- No Go/Python signal and role is not clearly backend/systems
- Expired/applications closed in the search result
- Requires 3+ years experience

For borderline leads, keep only if the estimated score is >= 3.0/5 and explain the concern in the summary.

### Step 4 — Dedup

Skip if already present in any of:
- `data/trackers/applications.md` (company + role match)
- `data/queues/pipeline.md` (URL match)
- `data/trackers/scan-history.tsv` (URL match with non-recheckable status)

Use `lib/pipeline-io.mjs` helpers when writing automation around this flow.

### Step 5 — Liveness Check

For each candidate that passes the profile gate, verify the posting is live before appending:
- Prefer Playwright when available: page title + role description + Apply button/control
- If only WebFetch is available, mark verification as unconfirmed in the summary

Skip if:
- 404/410 or redirect to closed page
- Page says applications are closed/no longer accepting/position filled
- Footer/navbar only with no JD content
- No Apply button or equivalent control

### Step 6 — Append to Pipeline

Write to `data/queues/pipeline.md` under `## Pending`:

```markdown
- [ ] [est {score}/5] {url} | {company} | {title} — {location}, {stipend}, {stack summary}
```

Use an estimated score only as prioritization, not as a final evaluation. The full `/career-ops pipeline` or JD evaluation still computes the official A-F/G score.

### Step 7 — Record in Scan History

Append to `data/trackers/scan-history.tsv`:

```tsv
{url}\t{date}\tleadgen-websearch\t{title}\t{company}\tadded\t{location}
```

For rejected leads worth remembering, record with a status such as:
- `skipped_low_score`
- `skipped_expired`
- `skipped_below_min_comp`
- `skipped_duplicate`

### Step 8 — People Discovery (Optional)

For each strong new lead (estimated score >= 3.8), find 1-2 people at that company:

```text
site:linkedin.com/in "{company}" "hiring manager" "{role}" recruiter
site:linkedin.com/in "{company}" "{role}" engineer
```

Do not spend more than 1-2 WebSearch queries per company. Store contact leads in the output summary for use with `contact` mode.

## Output Summary

```text
Leadgen Sweep — {YYYY-MM-DD}
WebSearch queries run: N
Total leads found: N
Profile-gate skipped: N
Duplicates skipped: N
Liveness failed: N
New offers added to pipeline: N
Contacts discovered: N
Pipeline is now at N pending

Top additions:
- {company} — {title} — est {score}/5 — why it passed

Skipped examples:
- {company} — {title} — reason
```

## When to Run

- Every 2-3 days
- After changing `config/profile.yml` target roles, stipend floor, or location preferences
- After adding or editing `search_queries` in `portals.yml`
