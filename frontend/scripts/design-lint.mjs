// Design-system guardrail linter for Onora Architecture Studio.
// Enforces AGENTS.md / Onora Design System laws:
// 1. No retired legacy hex colors anywhere in src/
// 2. No emoji characters anywhere in src/
import { readdirSync, readFileSync, statSync } from 'node:fs';
import { extname, join, relative } from 'node:path';
import { fileURLToPath } from 'node:url';

const rootDir = fileURLToPath(new URL('..', import.meta.url));
const srcDir = join(rootDir, 'src');

const RETIRED_HEXES = [
  '#3E7D5B',
  '#3E6B4F',
  '#4C7A5C',
  '#B3261E',
  '#D97706',
  '#5B7A9D',
  '#B76E79',
  '#8C6BAA',
  '#D8FF00',
];

const EMOJI_RE = /\p{Extended_Pictographic}/u;
const ALLOWED_EXTS = new Set(['.ts', '.tsx', '.css']);

function walk(dir) {
  const files = [];
  for (const entry of readdirSync(dir)) {
    const full = join(dir, entry);
    const stat = statSync(full);
    if (stat.isDirectory()) {
      files.push(...walk(full));
    } else if (ALLOWED_EXTS.has(extname(entry))) {
      files.push(full);
    }
  }
  return files;
}

const failures = [];
for (const file of walk(srcDir)) {
  const content = readFileSync(file, 'utf8');
  const rel = relative(rootDir, file);
  const lines = content.split('\n');
  lines.forEach((line, idx) => {
    const upper = line.toUpperCase();
    for (const hex of RETIRED_HEXES) {
      if (upper.includes(hex)) {
        failures.push(`${rel}:${idx + 1} contains banned/retired hex ${hex}`);
      }
    }
    if (EMOJI_RE.test(line)) {
      failures.push(`${rel}:${idx + 1} contains forbidden emoji character`);
    }
  });
}

if (failures.length > 0) {
  console.error('Onora design lint failed:\n' + failures.map((f) => `  - ${f}`).join('\n'));
  process.exit(1);
}

console.log('Onora design lint passed.');
