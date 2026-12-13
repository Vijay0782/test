# Mode: resume — Generate Tailored Resume PDF

Generate an ATS-optimized, keyword-injected resume PDF for a specific job using a report and `cv.md`.

## Invocation

```
/career-ops resume {report-slug-or-number}
```

Examples:
- `/career-ops resume 129`
- `/career-ops resume angel-one`

## Pipeline

### Step 1 — Load context

1. Resolve the report: find `data/reports/{num}-{slug}-*.md` by number or slug
2. Extract `REPORT_NUM` and `COMPANY_SLUG` from the filename
3. Read the report for: keywords, archetype, gaps, strengths, JD requirements
4. Read `cv.md` as the source of truth
5. Read `config/profile.yml` for candidate identity
6. Read `modes/_profile.md` for writing style calibration

### Step 2 — Content preparation

1. Extract 15-20 keywords from the report's "Keywords Extracted" section
2. Detect role archetype from the report → adapt framing
3. Rewrite Professional Summary: inject JD keywords + exit narrative bridge. **NEVER invent skills — only reformulate existing experience using JD vocabulary.**
4. Select top 3-4 most relevant projects for this role
5. Reorder experience bullets by JD relevance
6. Build competency grid from JD requirements (6-8 keyword phrases)
7. Inject keywords naturally into existing achievements

### Step 3 — Generate HTML

1. Read `templates/cv-template.html`
2. Replace `{{...}}` placeholders with personalized content:

| Placeholder | Source |
|-------------|--------|
| `{{LANG}}` | `en` or `es` (detect from report) |
| `{{PAGE_WIDTH}}` | `letter` (US/Canada) or `210mm` (rest of world) |
| `{{NAME}}` | `config/profile.yml → candidate.full_name` |
| `{{PHONE}}` | `config/profile.yml` (include only if non-empty) |
| `{{EMAIL}}` | `config/profile.yml` |
| `{{LINKEDIN_URL}}` | `config/profile.yml` |
| `{{LINKEDIN_DISPLAY}}` | `config/profile.yml` |
| `{{PORTFOLIO_URL}}` | `config/profile.yml` |
| `{{PORTFOLIO_DISPLAY}}` | `config/profile.yml` |
| `{{LOCATION}}` | `config/profile.yml` |
| `{{SECTION_SUMMARY}}` | "Professional Summary" (or translated) |
| `{{SUMMARY_TEXT}}` | Personalized summary with keywords |
| `{{SECTION_COMPETENCIES}}` | "Core Competencies" |
| `{{COMPETENCIES}}` | `<span class="competency-tag">keyword</span>` × 6-8 |
| `{{SECTION_EXPERIENCE}}` | "Work Experience" |
| `{{EXPERIENCE}}` | HTML for each role with reordered bullets |
| `{{SECTION_PROJECTS}}` | "Projects" |
| `{{PROJECTS}}` | HTML for top 3-4 projects |
| `{{SECTION_EDUCATION}}` | "Education" |
| `{{EDUCATION}}` | Education HTML |
| `{{SECTION_CERTIFICATIONS}}` | "Certifications" |
| `{{CERTIFICATIONS}}` | Certifications HTML |
| `{{SECTION_SKILLS}}` | "Skills" |
| `{{SKILLS}}` | Skills HTML |

3. Write HTML to `/tmp/resume-{num}-{company}.html`

### Step 4 — Compile PDF

Detect paper format from report's company location:
- US/Canada → `letter`
- Rest of world → `a4`

Execute:
```bash
node generate-pdf.mjs /tmp/resume-{num}-{company}.html output/{num}-{company}-cv.pdf --format={letter|a4}
```

### Step 5 — Validate section order

After rendering, validate that the HTML section order matches `cv.md`:
- Extract section titles from the rendered HTML
- Compare against `cv.md` section order
- Throw an error if sections are reordered (ATS compliance)

### Step 6 — Report

Tell the user:
- PDF path: `output/{num}-{company}-cv.pdf`
- Page count and file size
- Keyword coverage: how many JD keywords were injected
- Any gaps that couldn't be addressed

## ATS Rules (clean parsing)

- Single-column layout (no sidebars, no parallel columns)
- Standard headers: "Professional Summary", "Work Experience", "Education", "Skills", "Projects"
- No text in images/SVGs
- No critical info in PDF headers/footers (ATS ignores them)
- UTF-8, selectable text (not rasterized)
- Distributed JD keywords: Summary (top 5), first bullet of each role, Skills section

## Keyword injection strategy (ethical, truth-based)

Examples of legitimate reformulation:
- JD says "RAG pipelines" and CV says "LLM workflows with retrieval" → "RAG pipeline design and LLM orchestration workflows"
- JD says "MLOps" and CV says "observability, evals, error handling" → "MLOps and observability: evals, error handling, cost monitoring"
- JD says "stakeholder management" and CV says "collaborated with team" → "stakeholder management across engineering, operations, and business"

**NEVER add skills that the candidate does not have. Only reword real experience using the exact JD vocabulary.**

## PDF Design

- **Fonts**: Space Grotesk (headings, 600-700) + DM Sans (body, 400-500)
- **Fonts self-hosted**: `fonts/`
- **Header**: name in Space Grotesk 24px bold + gradient line `linear-gradient(to right, hsl(187,74%,32%), hsl(270,70%,45%))` 2px + contact row
- **Section headers**: Space Grotesk 13px, uppercase, letter-spacing 0.05em, color cyan primary
- **Body**: DM Sans 11px, line-height 1.5
- **Company names**: accent purple color `hsl(270,70%,45%)`
- **Margins**: 0.6in
- **Background**: pure white

## Post-generation

Update tracker if the job is already registered: change PDF from ❌ to ✅.
