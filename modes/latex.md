# Mode: latex — LaTeX Resume Export

Export the resume as a `.tex` file and compile to PDF via `tectonic` or `pdflatex`. Takes the generated resume PDF as input, outputs to `output/latex/`.

## Invocation

```
/career-ops latex {path-to-resume-pdf}
```

Examples:
- `/career-ops latex output/129-angel-one-cv.pdf`
- `/career-ops latex data/source-resume/resume.pdf`

If no path is provided, use `data/source-resume/resume.pdf` as default.

## Pipeline

### Step 1 — Extract text from PDF

Run `pdftotext` to extract raw text from the provided resume PDF:

```bash
pdftotext {input-pdf} /tmp/resume-latex-extract.txt
```

If `pdftotext` is not available, use Playwright: `browser_navigate` to the file path, then `browser_snapshot` to read the rendered text.

### Step 2 — Read profile and template

1. Read `config/profile.yml` for candidate identity and contact info
2. Read `templates/cv-template.tex` for the LaTeX template structure
3. Read `cv.md` for additional context (projects, skills, education details)

### Step 3 — Build JSON payload

Construct a JSON object from the extracted text and profile data:

```json
{
  "name": "Candidate Name",
  "contact_line": "City, Country | +phone",
  "email": { "url": "email@example.com", "display": "email@example.com" },
  "linkedin": { "url": "https://...", "display": "linkedin.com/in/..." },
  "github": { "url": "https://...", "display": "github.com/..." },
  "education": [...],
  "experience": [...],
  "projects": [...],
  "skills": [...]
}
```

### Step 4 — Generate .tex file

1. Resolve all `{{PLACEHOLDER}}` tokens in the template with JSON values
2. Apply LaTeX escaping to all user text:

| Character | Escape |
|-----------|--------|
| `&` | `\&` |
| `%` | `\%` |
| `$` | `\$` |
| `#` | `\#` |
| `_` | `\_` |
| `{` | `\{` |
| `}` | `\}` |
| `~` | `\textasciitilde{}` |
| `^` | `\textasciicircum{}` |
| `\` | `\textbackslash{}` |
| `→` | `$\rightarrow$` |

**Exception:** Do NOT escape LaTeX commands (`\resumeItem`, `\textbf`, etc.). URLs inside `\href{}` are validated by `sanitizeUrl()` but not LaTeX-escaped.

3. Write `.tex` file to `output/latex/{num}-{company}-cv.tex`
   - Extract `{num}` and `{company}` from the input PDF filename if it follows the `{num}-{company}-cv.pdf` pattern
   - If the input is `data/source-resume/resume.pdf`, use `source-resume-cv` as the slug

### Step 5 — Compile PDF

Run: `node generate-latex.mjs output/latex/{slug}.tex output/latex/{slug}.pdf`

The script validates structure, compiles via tectonic or pdflatex, and reports results.

### Step 6 — Report

Tell the user:
- `.tex` path and `.pdf` path
- File sizes
- Compilation status
- Engine used (tectonic or pdflatex)

## ATS Rules (same as resume mode)

- Single-column layout (enforced by template)
- Standard section headers: Education, Work Experience, Personal Projects, Technical Skills
- UTF-8, machine-readable via `\pdfgentounicode=1`
- Keywords distributed: first bullet of each role, skills section
- No images, no graphics, no color in body text

## Overleaf Compatibility

The generated `.tex` file uses only standard CTAN packages:

- `latexsym`, `fullpage`, `titlesec`, `marvosym`, `color`, `verbatim`, `enumitem`
- `hyperref`, `fancyhdr`, `babel`, `tabularx`, `fontawesome5`, `multicol`, `glyphtounicode`

Upload the `.tex` file directly to Overleaf — compiles with no extra configuration.
