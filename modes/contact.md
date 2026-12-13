# Mode: contact — Outreach Pipeline

Find the right people at a target company, enrich their context, and draft channel-appropriate outreach in the user's voice.

## Pipeline Overview

```
Stage 1 ──> Stage 2 ──> Stage 3
Discover    Enrich      Draft
```

## Stage 1 — People Discovery

Identify targets at the company via WebSearch:

- **Hiring manager** — person who leads the team hiring for this role
- **Recruiter** — talent acquisition, sourcing, or recruiting contact
- **Peers** — 2-3 people with similar roles on the team (indirect referral paths)
- **Interviewer** (if known) — someone who will interview the candidate

```bash
# Example WebSearch queries:
site:linkedin.com/in "{company}" "hiring manager" "{role}" recruiter talent acquisition
site:linkedin.com/in "{company}" "{role}" engineer developer
site:linkedin.com/in AND "{company}" AND "engineering manager"
```

**Output:** Ranked target list. Classify each by contact type. Select:
- **Primary** — person who benefits most from the candidate joining (usually hiring manager)
- **Alternative 1** — recruiter (easier reach, filters before hiring manager)
- **Alternative 2** — peer (indirect referral, best for warm intros)

## Stage 2 — Enrichment

Before drafting, build context for each target:

1. **Company pulse** — WebSearch for recent news, funding, product launches, org changes
2. **Target profile** — For the primary target, use Playwright to inspect their LinkedIn profile:
   - `browser_navigate` to their LinkedIn URL
   - `browser_snapshot` to read headline, recent activity, mutual connections
   - Note: shared connections, recent posts, common interests
3. **Role context** — Read the JD or report (if evaluating alongside contact mode) for team challenges and required skills

**Output:** Brief intelligence report per target:

```
{Name} — {Title} @ {Company}
LinkedIn: {url}
Recent activity: {post topics, hiring signals}
Mutuals: {names if any}
Company news: {relevant signal}
```

If Playwright LinkedIn inspection fails (restricted profile, login wall), note it and proceed with WebSearch data only.

## Stage 3 — Channel Selection + Draft

### Channel Heuristic

Pick one primary channel in this order:

| Priority | Channel | When |
|----------|---------|------|
| 1 | **Email** | If you find a company email pattern or direct email |
| 2 | **LinkedIn DM** | Default for connection requests + InMail |
| 3 | **Referral via peer** | If a strong peer contact was found in Stage 1 |

Use email when possible — higher response rates than LinkedIn DMs for cold outreach. Fall back to LinkedIn if no email is found.

### Calibrate Voice

Read `_profile.md` → `## Writing Style`. Apply bans from `_shared.md` → Brand-voice bans. The message must sound like the user wrote it, not like a template.

### Message Frameworks

Adapt by contact type and channel.

#### Email

**Subject:** Direct, specific, no cleverness. E.g. "Frontend Engineer — interest in {Company}"

**Recruiter (email):**
- **Line 1 (Fit)**: Direct match criteria — role, relevant experience, availability
- **Line 2 (Proof)**: Quantified achievement answering their screening questions
- **Line 3 (CTA)**: Request for a brief chat + availability window

**Hiring Manager (email):**
- **Line 1 (Hook)**: Specific challenge their team faces (from JD, blog, or news)
- **Line 2 (Proof)**: Candidate's best quantified achievement solving similar problems
- **Line 3 (CTA)**: "Open to discussing how I could contribute"
- Keep under 150 words. One specific ask.

**Peer (email, referral context):**
- **Line 1 (Interest)**: Genuine reference to their work or projects
- **Line 2 (Connection)**: What you're doing in the same space
- **Line 3 (CTA)**: "Would love to hear your perspective"
- DO NOT ask for a job referral directly in first message

#### LinkedIn DM (200-300 char limit)

**Recruiter (LinkedIn):**
- Sentence 1: Direct match — role, experience, availability
- Sentence 2: One quantified proof point
- Sentence 3: "Happy to share my CV if this aligns"

**Hiring Manager (LinkedIn):**
- Sentence 1: Specific team challenge from JD or news
- Sentence 2: Candidate's best achievement addressing it
- Sentence 3: "Would love to hear how your team is approaching [challenge]"

**Peer (LinkedIn):**
- Sentence 1: Genuine reference to their work (post, project, talk)
- Sentence 2: Something you're doing in the same space (NOT a job pitch)
- Sentence 3: "I've been working on similar problems, would love your take on [topic]"

**Interviewer (LinkedIn, pre-interview):**
- Sentence 1: Reference to something specific from their work
- Sentence 2: Light connection to your experience in that area
- Sentence 3: "Looking forward to our conversation on [date]"
- Light tone, not desperate. Shows preparation.

#### Referral Request (to peer, for warm intro)

Only if you found a mutual connection who can make the intro:

1. One clear ask
2. One concrete reason the intro makes sense
3. Optional: forwardable blurb about the candidate

### Versions

- EN (default)
- ES (if Spanish company or target)

### Final Output

Present per company:

```
## {Company} — {Role}

### Primary Target
{Name} — {Title}
Channel: Email / LinkedIn DM / Referral
{message draft}
Alternative: {Name} — {Title} ({justification})
{alternative draft if requested}
```

## Message Rules (all channels)

- NO corporate-speak
- NO "I'm passionate about..."
- NEVER share phone number
- NO fake curiosity hooks ("I've been wondering...")
- NO "Not X, just Y" framing
- NO bait questions
- NO "Excited to share" — tell them WHAT, not how you feel
- NO LinkedIn thought-leader cadence
- Something that makes them want to respond
- Specific beats generic every time
