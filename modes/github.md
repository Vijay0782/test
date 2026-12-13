# Mode: github -- GitHub Profile/Repo/Org Analysis

## Purpose

Analyze GitHub profiles, repositories, and organizations using the GitHub API. Fetches public data via `api.github.com` and presents a terminal dashboard + saved report file.

## Inputs

- `config/profile.yml` — candidate's GitHub URL (for own-profile CV integration)
- `cv.md` — CV (for suggesting proof point additions)

## Step 1 -- Parse Input

The `$mode` variable contains the argument after `/career-ops`.

Extract the input:
- If `$mode` is exactly `github`: the user didn't provide an input — ask: "What GitHub username, repo, or organization do you want to analyze?"
- If `$mode` starts with `github `: extract the remainder as the input (handles `career-ops github ri5hii`)
- Otherwise: treat the entire `$mode` as the input

Parse the input to determine what to analyze:

| Input pattern | Analysis type |
|---------------|---------------|
| Plain username (`ri5hii`, `santifer`) | **User profile** or **Org** (API distinguishes) |
| `owner/repo` (`ri5hii/Machina`, `vercel/next.js`) | **Repo** |
| Full URL (`https://github.com/ri5hii`) | Auto-parse → extract username or owner/repo |

## Step 2 -- Fetch Data

```bash
node analyze-github.mjs <input>
```

The script outputs JSON to stdout. Check for errors:

| Exit code | Error | What to do |
|-----------|-------|------------|
| 0 | Success | Parse JSON and proceed |
| 2 | Rate limited | Show message: "GitHub API rate limit reached (60 req/hr). Try again later." |
| 3 | Not found | Show: "No GitHub profile found for '{input}'." |
| 1 | Other error | Show error message from JSON |

Parse the JSON into a variable. The top-level structure:

```json
{
  "type": "user | repo | org",
  "input": "the original input",
  "fetchedAt": "ISO date",
  "rateLimit": { "used": N, "remaining": N, "limit": 60 },
  "data": { /* type-specific data */ },
  "summary": { /* pre-computed summary for dashboard */ }
}
```

## Step 3 -- Render Dashboard

### USER / ORG Dashboard

```
GitHub Analysis — {summary.label} ({fetchedAt.split('T')[0]})
━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━
Report: data/cache/github/{subfolder}/{NNN}-{slug}-{YYYY-MM-DD}.md
Input: {input}
Type: {summary.type}

📋 Profile Presence
  Bio: {bio || "—"}
  Location: {location || "—"}
  Company: {company || "—"}
  Blog: {blog || "—"}
  Email: {email || "—"}
  Twitter: {twitter || "—"}
  Recruiter-readiness: {score}/{maxScore} (bio+location+company+blog+email+twitter)

📊 Repository Output
  Public repos: {count} ({countNonFork} non-fork)
  Total stars: {totalStars} · Total forks: {totalForks}
  Described: {withDescription}/{count} · Licensed: {withLicense}/{count}
  Topics set: {withTopics}/{count}

🔤 Language Breakdown
  {lang} {pct}% █{bar}{pct}%
  (top languages by bytes across all repos)

⭐ Top Repos (by stars)
  {name} ({language}) — {stars}★ {description}

⏱ Recent Activity (last {N} events)
  • {event type} → {repo name} ({date})
  ...

🎯 Job-Fit Assessment
  ✅ strengths (e.g., "Go+Python = {pct}% — strong target alignment")
  ⚠️ gaps (e.g., "No bio — recruiters skip incomplete profiles")
  💡 suggestions
```

### REPO Dashboard

```
GitHub Repo Analysis — {summary.fullName} ({fetchedAt.split('T')[0]})
━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━
Report: data/cache/github/repo/{NNN}-{slug}-{YYYY-MM-DD}.md

📌 Overview
  {description || "No description"}
  Topics: {topics.join(', ') || "none"}
  Language: {language} · License: {license || "none"}

🔍 What It Does
  [AI synthesis from README excerpt + description + topics]
  Read the README excerpt from the JSON `data.readme` field.
  Use WebFetch on the repo page for additional context if needed.
  Synthesize a 3-5 sentence explanation of what the project does.

⚙️ How It Works
  [AI synthesis from README excerpt + repo structure]
  Analyze the README for architecture, tech choices, and design patterns.
  Synthesize a 3-5 sentence explanation of how it works.

💚 Development Health
  Last pushed: {relative date} ({staleDays}d ago)
  Open issues: {openIssues} · Archived: {archived}
  Maintenance: {active | stale | archived}
  README: ✅{hasReadme || ❌} · Wiki: {hasWiki ? '✅' : '❌'}
  {health assessment}

📊 Metrics
  Stars: {stars} · Forks: {forks} · Size: {size} KB
  Star rating: {health.starRating} ({stars > 100 ? 'popular' : stars > 10 ? 'notable' : 'emerging'})
```

## Step 4 -- AI Synthesis (Repo Only)

For repos, synthesize the **What It Does** and **How It Works** sections from the README excerpt in `data.readme`.

Technique:
- Read the first 3000 chars of the README from the JSON
- If the README is sparse or missing, use WebFetch to visit the repo page for more context
- Extract: problem it solves, tech stack, architecture, key features, how to use
- Write in clear, direct sentences — no fluff
- 3-5 sentences per section

## Step 5 -- Save Report

Create directories if needed:
```bash
mkdir -p data/cache/github/{users,repo,org}
```

Determine the target subfolder based on `type`:
- `user` → `data/cache/github/users/`
- `repo` → `data/cache/github/repo/`
- `org` → `data/cache/github/org/`

Determine the next number: list files in the target subfolder matching `{NNN}-*.md`, extract the NNN numbers, find max, add 1, zero-pad to 3 digits. If none exist, start at `001`.

**User/Org report template:**
```markdown
# GitHub Analysis: {summary.label} — {YYYY-MM-DD}

**URL:** {data.profile.htmlUrl}
**Type:** {summary.type}
**Analysis #:** {NNN}
**File:** data/cache/github/{subfolder}/{NNN}-{slug}-{YYYY-MM-DD}.md

## Profile
- **Name:** {name || "—"}
- **Bio:** {bio || "—"}
- **Location:** {location || "—"}
- **Company:** {company || "—"}
- **Followers:** {N} · **Following:** {N} · **Public repos:** {N}

## Summary
**Core identity:** {3-5 word tagline} {evidence from profile}. **Portfolio breadth:** {range of project types and languages}. **Signal strength:** {active development, profile signals, documentation quality}. **Risk factor:** {gaps that might hold candidate back}.

## Language Breakdown
| Language | % |
|----------|---|
| Go | 45% |
| Python | 30% |
| ... | ... |

## Top Repositories
| Repo | Language | Stars | Forks | Description |
|------|----------|-------|-------|-------------|
| machina | Go | 0 | 0 | async job engine |
| ... | ... | ... | ... | ... |

## Recent Activity
{events table}

## Assessment
{job-fit analysis}
```

**Repo report template:**
```markdown
# GitHub Analysis: {summary.fullName} — {YYYY-MM-DD}

**URL:** {data.repo.htmlUrl}
**Type:** Repository
**Analysis #:** {NNN}
**File:** data/cache/github/repo/{NNN}-{slug}-{YYYY-MM-DD}.md

## Overview
- **Description:** {description || "—"}
- **Topics:** {topics.join(', ') || "none"}
- **Language:** {language}
- **License:** {license || "none"}

## What It Does
{AI synthesis}

## How It Works
{AI synthesis}

## Development Health
| Metric | Value |
|--------|-------|
| Last push | {date} |
| Stars | {N} |
| Forks | {N} |
| Open issues | {N} |
| Archived | {Yes/No} |
| README | {✅/❌} |
| Wiki | {✅/❌} |

## Assessment
Evaluate across 5 dimensions. For each, note what the repo does well, where it falls short, and what would improve it.

### Coding Practices
- **Strengths:** {code organization, naming, error handling, testing patterns}
- **Gaps:** {missing tests, no linting, inconsistent patterns}
- **Suggestions:** {specific improvements to code quality}

### Concepts
- **Strengths:** {understanding of domain concepts, design patterns, abstractions chosen}
- **Gaps:** {missing or misapplied concepts, architectural blind spots}
- **Suggestions:** {concepts to study or apply next}

### System Architecture
- **Strengths:** {module boundaries, separation of concerns, scalability thinking}
- **Gaps:** {tight coupling, missing boundaries, insufficient abstraction}
- **Suggestions:** {architectural improvements}

### Implementation
- **Strengths:** {completeness of features, robustness, edge case handling}
- **Gaps:** {missing features, brittle paths, incomplete error handling}
- **Suggestions:** {implementation priorities}

### Actions
- **Strengths:** {CI/CD, release process, documentation, community engagement}
- **Gaps:** {no automation, poor docs, no contributor pipeline}
- **Suggestions:** {next operational steps}

## Tech Stack
| Language | % |
|----------|---|
| Go | 75% |
| Shell | 25% |
```

## Step 6 -- Own-Profile CV Integration

If the analyzed user matches the candidate's own GitHub URL (check `config/profile.yml`):
- After displaying the dashboard, ask:
  > "This is your GitHub profile. Want me to add any of these to your CV or article-digest?
  >   - Language breakdown (Go {pct}%, Python {pct}%)
  >   - Total stars ({N}) or repo count ({N})
  >   - Specific project metrics
  >   - Bio/profile improvements
  >
  > Say 'yes' and I'll ask what specifically to add."
- Only update `cv.md` or `article-digest.md` on explicit user confirmation.

## Step 7 -- Summary

After running:
> "GitHub analysis saved to data/cache/github/{subfolder}/{NNN}-{slug}-{YYYY-MM-DD}.md"
>
> {If own profile}: "Want to update your CV with any of these metrics?"
> {If rate limit warning}: "Rate limit: {N}/{60} remaining."
