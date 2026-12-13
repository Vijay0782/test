import { readFileSync, writeFileSync, existsSync, readdirSync } from 'fs';

const NUM_FILE = '.report-num-sentinel';
const REPORTS_DIR = 'reports';

function getNextNum() {
  const existing = existsSync(NUM_FILE) ? parseInt(readFileSync(NUM_FILE, 'utf-8').trim(), 10) : 0;
  const reports = existsSync(REPORTS_DIR) ? readdirSync(REPORTS_DIR).filter(f => f.match(/^\d{3}-/)) : [];
  const maxFromFiles = reports.length > 0 ? Math.max(...reports.map(f => parseInt(f.split('-')[0], 10))) : 0;
  const next = Math.max(existing, maxFromFiles) + 1;
  writeFileSync(NUM_FILE, String(next), 'utf-8');
  return next;
}

function releaseNum(num) {
  const current = existsSync(NUM_FILE) ? parseInt(readFileSync(NUM_FILE, 'utf-8').trim(), 10) : 0;
  if (num <= current) {
    writeFileSync(NUM_FILE, String(num - 1), 'utf-8');
  }
}

const args = process.argv.slice(2);
if (args.includes('--release') && args.length > 1) {
  const num = parseInt(args[args.indexOf('--release') + 1], 10);
  releaseNum(num);
  console.log(`Released sentinel for #${num.toString().padStart(3, '0')}`);
} else {
  const num = getNextNum();
  console.log(`#${num.toString().padStart(3, '0')}`);
}