#!/usr/bin/env node
/**
 * export-tracker.mjs — Export applications.md to CSV
 *
 * Usage:
 *   node export-tracker.mjs                         # stdout
 *   node export-tracker.mjs data/reports/tracker.csv  # to file
 */

import { readFileSync, writeFileSync, existsSync } from 'fs';
import { join, dirname } from 'path';
import { fileURLToPath } from 'url';

const __dirname = dirname(fileURLToPath(import.meta.url));
const TRACKER = join(__dirname, 'data', 'trackers', 'applications.md');
const OUTREACH = join(__dirname, 'data', 'trackers', 'outreach.md');

function escapeCSV(val) {
  if (val == null) return '';
  const s = String(val);
  if (s.includes(',') || s.includes('"') || s.includes('\n') || s.includes('|')) {
    return '"' + s.replace(/"/g, '""') + '"';
  }
  return s;
}

function stripPipe(str) {
  return str.replace(/\|/g, ';');
}

function parseTracker(filepath) {
  const content = readFileSync(filepath, 'utf-8');
  const lines = content.split('\n');

  const headerLine = lines.find(l => l.trim().startsWith('| # |'));
  if (!headerLine) {
    console.error('Could not find table header in applications.md');
    process.exit(1);
  }

  const headerIdx = lines.indexOf(headerLine);
  const dataLines = lines.slice(headerIdx + 2).filter(l => {
    const t = l.trim();
    return t.startsWith('|') && t.endsWith('|') && !t.includes('---');
  });

  const headers = ['#', 'Date', 'Company', 'Role', 'Score', 'Status', 'PDF', 'Report', 'Notes'];

  const rows = dataLines.map(line => {
    const cells = line
      .replace(/^\||\|$/g, '')
      .split('|')
      .map(c => c.trim());
    return headers.map((h, i) => {
      const val = cells[i] || '';
      if (h === 'Report' && val.startsWith('[')) {
        return val.replace(/^\[(\d+)\]\((.+?)\)$/, '$1|$2');
      }
      return val;
    });
  });

  rows.sort((a, b) => parseInt(b[0]) - parseInt(a[0]));

  return { headers, rows };
}

function parseOutreach(filepath) {
  const content = readFileSync(filepath, 'utf-8');
  const lines = content.split('\n');

  const headerLine = lines.find(l => l.trim().startsWith('| # |'));
  if (!headerLine) {
    console.error('Could not find table header in outreach.md');
    process.exit(1);
  }

  const dataLines = lines.filter(l => {
    const t = l.trim();
    return t.startsWith('|') && /^\|\s*\d+\s*\|/.test(t);
  });

  const headers = ['#', 'Date', 'Company', 'Contact', 'Title', 'Channel', 'Summary', 'Status', 'Response', 'Next FU', 'Notes'];

  const rows = dataLines.map(line => {
    const cells = line
      .replace(/^\||\|$/g, '')
      .split('|')
      .map(c => c.trim());
    return headers.map((h, i) => cells[i] || '');
  });

  rows.sort((a, b) => parseInt(b[0]) - parseInt(a[0]));
  return { headers, rows };
}

const isOutreach = process.argv.includes('--outreach');
const args = process.argv.filter(a => !a.startsWith('--'));
const outPath = args[2] || (isOutreach ? args[3] : args[2]) || null;

let headers, rows;
if (isOutreach) {
  ({ headers, rows } = parseOutreach(OUTREACH));
} else {
  ({ headers, rows } = parseTracker(TRACKER));
}

const csvLines = [headers.join(','), ...rows.map(r => r.map(escapeCSV).join(','))];
const csv = csvLines.join('\n') + '\n';

if (outPath) {
  writeFileSync(outPath, csv, 'utf-8');
  console.log(`Exported ${rows.length} entries to ${outPath}`);
} else {
  process.stdout.write(csv);
}
