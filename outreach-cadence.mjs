#!/usr/bin/env node
/**
 * outreach-cadence.mjs — Outreach Follow-up Cadence Tracker
 *
 * Parses data/trackers/outreach.md, calculates follow-up cadence for cold
 * outreach (LinkedIn, email, cold mail), and outputs results.
 *
 * Cadence rules (stricter than applications — cold outreach decays faster):
 *   Sent first follow-up: 3 days
 *   Sent subsequent: 5 days
 *   Max follow-ups: 3
 *   Opened: 2 days (they read it, strike while warm)
 *   Responded: 1 day (reply immediately)
 *
 * Usage:
 *   node outreach-cadence.mjs                    # JSON to stdout
 *   node outreach-cadence.mjs --summary          # human-readable dashboard
 *   node outreach-cadence.mjs --overdue-only     # JSON, only overdue/urgent
 *   node outreach-cadence.mjs --export path.csv  # export to CSV
 */

import { readFileSync, writeFileSync, existsSync } from 'fs';
import { join, dirname } from 'path';
import { fileURLToPath } from 'url';

const __dirname = dirname(fileURLToPath(import.meta.url));
const OUTREACH_FILE = join(__dirname, 'data/trackers/outreach.md');

// -- CLI args --
const args = process.argv.slice(2);
const summaryMode = args.includes('--summary');
const overdueOnly = args.includes('--overdue-only');
const exportIdx = args.indexOf('--export');
const exportPath = exportIdx !== -1 ? args[exportIdx + 1] : null;

// -- Cadence config (outreach is faster than applications) --
const CADENCE = {
  sent_first: 3,
  sent_subsequent: 5,
  sent_max_followups: 3,
  opened_initial: 2,
  opened_subsequent: 5,
  responded_initial: 1,
  responded_subsequent: 3,
};

const ACTIONABLE_STATUSES = ['sent', 'opened', 'responded'];

// -- Helpers --
function today() {
  return new Date(new Date().toISOString().split('T')[0]);
}

function parseDate(dateStr) {
  if (!dateStr || !/^\d{4}-\d{2}-\d{2}$/.test(dateStr.trim())) return null;
  return new Date(dateStr.trim());
}

function daysBetween(d1, d2) {
  return Math.floor((d2 - d1) / (1000 * 60 * 60 * 24));
}

function addDays(date, days) {
  const result = new Date(date);
  result.setUTCDate(result.getUTCDate() + days);
  return result.toISOString().split('T')[0];
}

const STATUS_LABELS = {
  sent: 'Sent', opened: 'Opened', responded: 'Responded',
  meeting: 'Meeting', rejected: 'Rejected', no_response: 'No Response', discarded: 'Discarded',
};

const STATUS_ORDER = ['responded', 'meeting', 'opened', 'sent', 'no_response', 'rejected', 'discarded'];

// -- Parse outreach.md --
function parseOutreach() {
  if (!existsSync(OUTREACH_FILE)) return [];
  const content = readFileSync(OUTREACH_FILE, 'utf-8');
  const entries = [];
  for (const line of content.split('\n')) {
    if (!line.startsWith('|')) continue;
    const parts = line.split('|').map(s => s.trim());
    if (parts.length < 11) continue;
    const num = parseInt(parts[1]);
    if (isNaN(num)) continue;
    entries.push({
      num,
      date: parts[2],
      company: parts[3],
      contact: parts[4],
      title: parts[5],
      channel: parts[6],
      summary: parts[7],
      status: normalizeStatus(parts[8]),
      response: parts[9] || '—',
      nextFU: parts[10] || '',
      notes: parts[11] || '',
    });
  }
  return entries;
}

function normalizeStatus(raw) {
  const s = raw.trim().toLowerCase();
  const map = {
    'sent': 'sent', 'opened': 'opened', 'read': 'opened',
    'responded': 'responded', 'replied': 'responded',
    'meeting': 'meeting', 'scheduled': 'meeting',
    'rejected': 'rejected', 'no response': 'no_response', 'no_response': 'no_response',
    'discarded': 'discarded', 'dead': 'discarded',
  };
  return map[s] || s;
}

// -- Compute urgency --
function computeUrgency(normalized, daysSince, followupCount, status) {
  if (normalized === 'sent') {
    if (followupCount >= CADENCE.sent_max_followups) return 'cold';
    if (followupCount === 0 && daysSince >= CADENCE.sent_first) return 'overdue';
    if (followupCount > 0 && daysSince >= CADENCE.sent_subsequent) return 'overdue';
    return 'waiting';
  }
  if (normalized === 'opened') {
    if (daysSince >= CADENCE.opened_initial) return 'urgent';
    return 'waiting';
  }
  if (normalized === 'responded') {
    if (daysSince >= CADENCE.responded_initial) return 'urgent';
    return 'waiting';
  }
  return 'waiting';
}

function computeNextFU(normalized, date, lastFollowupDate, followupCount) {
  if (normalized === 'sent') {
    if (followupCount >= CADENCE.sent_max_followups) return null;
    if (followupCount === 0) return addDays(parseDate(date), CADENCE.sent_first);
    if (lastFollowupDate) return addDays(parseDate(lastFollowupDate), CADENCE.sent_subsequent);
    return addDays(parseDate(date), CADENCE.sent_first);
  }
  if (normalized === 'opened') {
    return addDays(parseDate(date), CADENCE.opened_subsequent);
  }
  if (normalized === 'responded') {
    return addDays(parseDate(date), CADENCE.responded_subsequent);
  }
  return null;
}

// -- Extract follow-ups from notes --
function extractContacts(notes) {
  if (!notes) return [];
  const emailRegex = /[\w.-]+@[\w.-]+\.\w+/g;
  return (notes.match(emailRegex) || []).map(email => ({ email }));
}

// -- Analyze --
function analyze() {
  const entries = parseOutreach();
  if (entries.length === 0) {
    return { error: 'No outreach entries found in data/trackers/outreach.md.' };
  }

  const now = today();
  const result = [];

  for (const e of entries) {
    const norm = normalizeStatus(e.status);
    if (!ACTIONABLE_STATUSES.includes(norm)) continue;

    const date = parseDate(e.date);
    if (!date) continue;

    const daysSince = daysBetween(date, now);
    const followupCount = 0; // could track follow-ups per entry in future
    const urgency = computeUrgency(norm, daysSince, followupCount, e.status);
    const nextFU = computeNextFU(norm, e.date, null, followupCount);
    const nextDate = nextFU ? parseDate(nextFU) : null;
    const daysUntilNext = nextDate ? daysBetween(now, nextDate) : null;
    const contacts = extractContacts(e.notes);

    result.push({
      num: e.num, date: e.date, company: e.company, contact: e.contact,
      title: e.title, channel: e.channel, summary: e.summary,
      status: norm, response: e.response, notes: e.notes,
      contacts, daysSince, followupCount, urgency,
      nextFollowupDate: nextFU, daysUntilNext,
    });
  }

  const urgencyOrder = { urgent: 0, overdue: 1, waiting: 2, cold: 3 };
  result.sort((a, b) => (urgencyOrder[a.urgency] ?? 9) - (urgencyOrder[b.urgency] ?? 9));

  const filtered = overdueOnly
    ? result.filter(e => e.urgency === 'overdue' || e.urgency === 'urgent')
    : result;

  // Compute channel breakdown
  const all = parseOutreach();
  const channelCounts = {};
  const statusCounts = {};
  for (const e of all) {
    const norm = normalizeStatus(e.status);
    channelCounts[e.channel] = (channelCounts[e.channel] || 0) + 1;
    statusCounts[norm] = (statusCounts[norm] || 0) + 1;
  }

  // Response rate
  const totalSent = all.filter(e => normalizeStatus(e.status) !== 'discarded').length;
  const totalResponded = all.filter(e => {
    const n = normalizeStatus(e.status);
    return n === 'responded' || n === 'meeting';
  }).length;
  const responseRate = totalSent > 0 ? (totalResponded / totalSent * 100) : 0;

  return {
    metadata: {
      analysisDate: now.toISOString().split('T')[0],
      totalTracked: entries.length,
      actionable: result.length,
      overdue: result.filter(e => e.urgency === 'overdue').length,
      urgent: result.filter(e => e.urgency === 'urgent').length,
      cold: result.filter(e => e.urgency === 'cold').length,
      waiting: result.filter(e => e.urgency === 'waiting').length,
      responseRate: Math.round(responseRate * 10) / 10,
      channelBreakdown: channelCounts,
      statusBreakdown: statusCounts,
    },
    entries: filtered,
    cadenceConfig: CADENCE,
  };
}

// -- Summary dashboard --
function printSummary(result) {
  if (result.error) {
    console.log(`\n${result.error}\n`);
    return;
  }

  const { metadata, entries } = result;

  console.log(`\n${'='.repeat(70)}`);
  console.log(`  Outreach Cadence Dashboard — ${metadata.analysisDate}`);
  console.log(`  ${metadata.totalTracked} total, ${metadata.actionable} actionable`);
  console.log(`  Response rate: ${metadata.responseRate}%`);
  console.log(`${'='.repeat(70)}\n`);

  console.log(`  ${metadata.urgent} urgent | ${metadata.overdue} overdue | ${metadata.waiting} waiting | ${metadata.cold} cold\n`);

  // Channel breakdown
  if (metadata.channelBreakdown) {
    const chParts = Object.entries(metadata.channelBreakdown)
      .map(([ch, count]) => `${ch}:${count}`);
    console.log(`  Channels: ${chParts.join('  ')}\n`);
  }

  if (entries.length === 0) {
    console.log('  No actionable outreach entries.\n');
    return;
  }

  const urgencyIcon = { urgent: 'URGENT', overdue: 'OVERDUE', waiting: 'waiting', cold: 'COLD' };
  console.log('  ' + '#'.padEnd(4) + 'Company'.padEnd(16) + 'Contact'.padEnd(18) + 'Chnl'.padEnd(8) + 'Days'.padEnd(5) + 'Status'.padEnd(12) + 'Next FU'.padEnd(12) + 'Urgency');
  console.log('  ' + '-'.repeat(85));

  for (const e of entries) {
    const urgLabel = urgencyIcon[e.urgency] || e.urgency;
    const nextStr = e.nextFollowupDate || '-';
    const statusLabel = STATUS_LABELS[e.status] || e.status;
    const chLabel = e.channel.substring(0, 7);
    const contactLabel = e.contact.substring(0, 17);
    console.log(
      '  ' +
      String(e.num).padEnd(4) +
      e.company.substring(0, 15).padEnd(16) +
      contactLabel.padEnd(18) +
      chLabel.padEnd(8) +
      String(e.daysSince).padEnd(5) +
      statusLabel.padEnd(12) +
      nextStr.padEnd(12) +
      urgLabel
    );
  }

  console.log('');
}

// -- CSV export --
function exportCSV(filepath) {
  const entries = parseOutreach();
  if (entries.length === 0) {
    console.error('No outreach entries to export.');
    process.exit(1);
  }

  const headers = ['#', 'Date', 'Company', 'Contact', 'Title', 'Channel', 'Summary', 'Status', 'Response', 'Next FU', 'Notes'];
  const rows = entries.map(e => [
    e.num, e.date, e.company, e.contact, e.title, e.channel,
    e.summary, e.status, e.response, e.nextFU, e.notes,
  ]);

  const csv = [
    headers.join(','),
    ...rows.map(r => r.map(v => {
      const s = String(v);
      if (s.includes(',') || s.includes('"') || s.includes('\n')) {
        return '"' + s.replace(/"/g, '""') + '"';
      }
      return s;
    }).join(',')),
  ].join('\n') + '\n';

  if (filepath) {
    writeFileSync(filepath, csv, 'utf-8');
    console.log(`Exported ${entries.length} outreach entries to ${filepath}`);
  } else {
    process.stdout.write(csv);
  }
}

// -- Run --
const result = analyze();

if (exportPath) {
  exportCSV(exportPath);
} else if (summaryMode) {
  printSummary(result);
} else {
  console.log(JSON.stringify(result, null, 2));
}

if (result?.error) process.exit(1);
