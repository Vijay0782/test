# Mode: letter — Cover Letter Generator

Generate a tailored cover letter PDF for a specific role. Interactive flow — asks four angle prompts before drafting.

## Invocation

```
/career-ops letter {report-slug-or-number}
```

Examples:
- `/career-ops letter 129`
- `/career-ops letter angel-one`

## Pipeline

### Step 1 — Load context

1. Resolve the report: find `data/reports/{num}-{slug}-*.md` by number or slug
2. Read the report for: company, role, score, gaps, strengths, archetype
3. Read `cv.md` for proof points and experience
4. Read `config/profile.yml` for candidate identity
5. Read `modes/_profile.md` for writing style calibration

### Step 2 — Company research

Run a quick WebSearch for:
- Company mission / what they do (1 sentence)
- Recent news or product launches (last 3 months)
- Any specific team or initiative mentioned in the JD

### Step 3 — Interactive prompts

Ask the user these four questions one at a time (or all at once if they prefer):

**1. Why this company?**
> What specifically draws you to {company}? (e.g., their approach to X, the team's focus on Y, a recent product Z)

**2. What problems do you want to solve?**
> What challenge at {company} excites you most? (from the JD, news, or your own research)

**3. What's your approach?**
> How would you contribute in the first 90 days? (1-2 sentences — be specific)

**4. Tone?**
> Formal / Conversational / Direct / Enthusiastic

### Step 4 — Draft

Using the user's answers + report context + cv.md proof points, draft the cover letter:

**Structure:**
1. **Opening** (2-3 sentences): Direct hook — reference a specific company challenge or initiative. No "I'm writing to express my interest."
2. **Body** (3-4 sentences): Map 2-3 proof points from cv.md to the role's requirements. Quantify where possible.
3. **Closing** (1-2 sentences): Reference the specific role. One clear CTA (e.g., "open to discussing how I could contribute").

**Rules:**
- Under 250 words
- NO corporate-speak ("I'm passionate about...", "I'm excited to...")
- NO fake curiosity hooks ("I've been wondering...")
- Use the candidate's writing style from `_profile.md`
- Mirror 2-3 keywords from the JD naturally
- Never share phone number

### Step 5 — Present draft

Show the draft in chat and ask:
> "Want me to generate the PDF, or should I adjust anything?"

Wait for user approval before proceeding.

### Step 6 — Generate PDF

On approval:

1. Build HTML from a cover letter template (single-page, clean layout)
2. Write to `/tmp/letter-{num}-{company}.html`
3. Execute:
```bash
node generate-pdf.mjs /tmp/letter-{num}-{company}.html output/cover-letter/{num}-{company}-letter.pdf --format=a4
```
4. Report: PDF path, file size, page count

## Cover Letter HTML Template

Use a minimal, ATS-friendly template:

- **Font:** DM Sans 11px, line-height 1.6
- **Layout:** Single column, 1in margins
- **Structure:** Date → Company address block → Salutation → Body → Closing → Signature
- **No graphics, no columns, no colors** — pure text, ATS-parseable

## Cover Letter Template HTML

```html
<!DOCTYPE html>
<html lang="{{LANG}}">
<head>
  <meta charset="UTF-8">
  <style>
    @page { size: A4; margin: 1in; }
    body { font-family: 'DM Sans', sans-serif; font-size: 11pt; line-height: 1.6; color: #1a1a1a; }
    .date { margin-bottom: 24px; }
    .company-block { margin-bottom: 24px; }
    .salutation { margin-bottom: 16px; }
    .body p { margin-bottom: 12px; }
    .closing { margin-top: 24px; }
    .signature { margin-top: 48px; }
  </style>
</head>
<body>
  <div class="date">{{DATE}}</div>
  <div class="company-block">
    {{COMPANY_NAME}}<br>
    {{COMPANY_ADDRESS}}
  </div>
  <div class="salutation">Dear {{SALUTATION}},</div>
  <div class="body">
    {{PARAGRAPHS}}
  </div>
  <div class="closing">Best regards,</div>
  <div class="signature">{{CANDIDATE_NAME}}</div>
</body>
</html>
```
