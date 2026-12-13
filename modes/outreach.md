# Mode: outreach — Cold Outreach Cadence Tracker

## Purpose

Track cold outreach (LinkedIn, email, cold mail) separately from applications. Faster cadence, different tone, no application context needed.

## Inputs

- `data/trackers/outreach.md` — Outreach tracker
- `config/profile.yml` — User profile (name, identity)
- `cv.md` — CV for proof points in drafts

## Step 1 — Run Cadence Script

```bash
node outreach-cadence.mjs
```

Parse the JSON output. It contains:

| Key | Contents |
|-----|----------|
| `metadata` | Analysis date, total tracked, actionable count, overdue/urgent/cold/waiting counts, response rate, channel breakdown |
| `entries` | Per-outreach: company, contact, channel, status, days since, urgency, next follow-up date |
| `cadenceConfig` | Cadence rules (sent: 3d first / 5d subsequent, opened: 2d, responded: 1d) |

If no entries or no actionable ones, tell the user:
> "No active outreach entries. Use `/career-ops leadgen` to discover companies, then add coldmails to `data/trackers/outreach.md`."

## Step 2 — Display Dashboard

Show a summary dashboard:

```
Outreach Cadence Dashboard — {date}
{N} total, {N} actionable | Response rate: {N}%
{N} urgent | {N} overdue | {N} waiting | {N} cold
Channels: {channel breakdown}
```

Then a per-entry table sorted by urgency (urgent > overdue > waiting > cold):

```
#  Company    Contact          Chnl     Days  Status  Next FU      Urgency
```

**Visual indicators:**
- **URGENT** — respond within 24 hours (opened or responded)
- **OVERDUE** — follow-up is past due (sent, past cadence)
- **waiting (N days)** — on track, follow-up scheduled
- **COLD** — max follow-ups reached, suggest closing

## Step 3 — Generate Follow-up Drafts

For each **overdue** or **urgent** entry:

1. Read `cv.md` for proof points
2. Read `config/profile.yml` for candidate name and identity

### Cold Mail / Email Follow-up (sent, first follow-up)

Generate a 2-3 sentence email:

1. **Sentence 1:** Gentle reminder of who you are + context ("I reached out last week about...").
2. **Sentence 2:** One concrete value-add (project, skill, or achievement from cv.md).
3. **Sentence 3:** Soft ask — brief call or reply when they have a moment.

**Rules:**
- Concise — they don't know you yet
- Professional but warm
- No "just checking in", "following up", "touching base"
- Under 100 words
- Include subject line with company name

### Opened Follow-up (they read it)

Shorter (2 sentences):
1. "Noticed you saw my note — happy to elaborate on [specific point]."
2. Soft ask.

### Replied Follow-up (they responded)

Treat as a conversation, not a template. Match their tone and length. Suggest a specific next step (call, portfolio review).

### Cold (3+ follow-ups sent)

Do NOT generate another draft. Instead suggest:
> "This outreach has had {N} follow-ups with no response. Consider:
> - Moving to `Discarded` status
> - Trying a different contact at the same company
> - Letting it rest and revisiting in 30 days"

## Step 4 — Present Drafts

```
## Outreach: {Company} — {Contact} (#{num})

**Channel:** {channel}
**Days since initial outreach:** {N}
**Follow-ups sent:** {N}
**Urgency:** {urgency}

{draft text}
```

## Step 5 — Record Follow-ups

After the user confirms they sent a follow-up, update `data/trackers/outreach.md`:
- Update the `Next FU` column with the new follow-up date (based on cadence rules)
- Append to the `Notes` column: "FU {N} sent {YYYY-MM-DD}"
- If they responded, update `Status` to `Responded` and fill `Response`

## Cadence Rules

| Status | First follow-up | Subsequent | Max attempts |
|--------|----------------|------------|-------------|
| Sent | 3 days | Every 5 days | 3 |
| Opened | 2 days (strike while warm) | Every 5 days | 2 |
| Responded | Reply within 1 day | Every 3 days | No limit |

These can be overridden via flags: `--sent-first N --sent-subsequent N --sent-max N`
