#!/usr/bin/env node

import { existsSync, readFileSync, writeFileSync } from 'fs';

const INPUT = process.argv[2] || 'data/intake/manual-intake.csv';
const PIPELINE = 'data/queues/pipeline.md';

if (!existsSync(INPUT)) {
  console.error(`Input file not found: ${INPUT}`);
  process.exit(1);
}

if (!existsSync(PIPELINE)) {
  writeFileSync(PIPELINE, '# Pipeline Inbox\n\n## Pending\n\n## Processed\n', 'utf-8');
}

const csv = readFileSync(INPUT, 'utf-8').split(/\r?\n/);
const rows = csv.slice(3).filter(Boolean);

const TRAKER = 'data/trackers/applications.md';
const existing = new Set();
if (existsSync(TRAKER)) {
  const tsv = readFileSync(TRAKER, 'utf-8');
  for (const line of tsv.split(/\r?\n/)) {
    const parts = line.split('|').map(s => s.trim());
    // parts[1]=#num, parts[3]=Company, parts[4]=Role
    if (parts.length >= 6 && /^\d+$/.test(parts[1])) {
      existing.add(`${parts[3].toLowerCase()}|${parts[4].toLowerCase()}`);
    }
  }
}

const pending = [];
for (const line of rows) {
  const cols = splitCsvLine(line);
  if (cols.length < 7) continue;
  const company = (cols[1] || '').trim();
  const role = (cols[2] || '').trim();
  const url = (cols[5] || '').trim();
  const status = (cols[9] || '').trim().toLowerCase();
  if (!url || !/^https?:\/\//i.test(url)) continue;
  if (status !== 'new') continue;
  const key = `${company.toLowerCase()}|${role.toLowerCase()}`;
  if (existing.has(key)) continue;
  pending.push({ company, role, url });
}

if (pending.length === 0) {
  console.log('No importable pending URLs found.');
  process.exit(0);
}

let pipelineText = readFileSync(PIPELINE, 'utf-8');

// Collect existing URLs in pipeline (both Pending and Processed)
const seenUrls = new Set();
for (const m of pipelineText.matchAll(/- \[[ x]\] (https?:\/\/\S+)/g)) seenUrls.add(m[1]);

// Collect company+role pairs already in pipeline (catches Processed entries with different URLs)
const seenKeys = new Set();
for (const line of pipelineText.split(/\r?\n/)) {
  const parts = line.split('|').map(s => s.trim());
  if (parts.length >= 4) {
    const pCompany = parts[2];
    const pRole = parts[3];
    if (pCompany && pRole && pCompany !== '—' && !pCompany.startsWith('#')) {
      seenKeys.add(`${pCompany.toLowerCase()}|${pRole.toLowerCase()}`);
    }
  }
}

const newLines = pending
  .filter(p => !seenUrls.has(p.url))
  .filter(p => !seenKeys.has(`${p.company.toLowerCase()}|${p.role.toLowerCase()}`))
  .map(p => `- [ ] ${p.url} | ${p.company} | ${p.role}`);

if (newLines.length === 0) {
  console.log('All URLs already exist in pipeline.');
  process.exit(0);
}

// Prefer English headings, but keep compatibility with existing files.
const pendingMarker = pipelineText.includes('## Pending') ? '## Pending' : '## Pendientes';
const idx = pipelineText.indexOf(pendingMarker);
if (idx === -1) {
  pipelineText += `\n\n${pendingMarker}\n\n${newLines.join('\n')}\n`;
} else {
  const insertAt = pipelineText.indexOf('\n## ', idx + pendingMarker.length);
  const at = insertAt === -1 ? pipelineText.length : insertAt;
  pipelineText = `${pipelineText.slice(0, at)}\n${newLines.join('\n')}\n${pipelineText.slice(at)}`;
}

writeFileSync(PIPELINE, pipelineText, 'utf-8');
console.log(`Imported ${newLines.length} URL(s) into ${PIPELINE}`);

function splitCsvLine(line) {
  const out = [];
  let cur = '';
  let q = false;
  for (let i = 0; i < line.length; i++) {
    const ch = line[i];
    if (ch === '"') {
      if (q && line[i + 1] === '"') {
        cur += '"';
        i++;
      } else {
        q = !q;
      }
      continue;
    }
    if (ch === ',' && !q) {
      out.push(cur);
      cur = '';
      continue;
    }
    cur += ch;
  }
  out.push(cur);
  return out;
}
