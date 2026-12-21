#!/usr/bin/env node
// Dependency-free Keep-a-Changelog upsert/check CLI for `v*` release tags.
// Only Node builtins (fs, path, url) — same style as scripts/check-doc-links.mjs.

import fs from 'node:fs';
import path from 'node:path';
import { fileURLToPath, pathToFileURL } from 'node:url';

const SECTIONS = ['Added', 'Changed', 'Fixed', 'Removed', 'Breaking'];
const VERSION_RE = /^\d+\.\d+\.\d+$/;
const DATE_RE = /^\d{4}-\d{2}-\d{2}$/;

export class ActionableError extends Error {}

export function usage() {
  return [
    'Usage:',
    '  node scripts/changelog.mjs upsert --version X.Y.Z --date YYYY-MM-DD --notes-file <path> [--file CHANGELOG.md] [--dry-run]',
    '  node scripts/changelog.mjs check --version X.Y.Z [--file CHANGELOG.md]',
  ].join('\n');
}

function escapeRegExp(value) {
  return value.replace(/[.*+?^${}()|[\]\\]/g, '\\$&');
}

export function parseArgs(argv) {
  const command = argv[0];
  if (command !== 'upsert' && command !== 'check') {
    throw new ActionableError(`Unknown command ${JSON.stringify(command ?? '')}. Use upsert or check.`);
  }

  const opts = { command, dryRun: false };
  const allowed = command === 'upsert'
    ? new Set(['version', 'date', 'notes-file', 'file', 'dry-run'])
    : new Set(['version', 'file']);

  for (let i = 1; i < argv.length; i++) {
    const arg = argv[i];
    if (!arg.startsWith('--')) throw new ActionableError(`Unexpected argument ${JSON.stringify(arg)}.`);
    const key = arg.slice(2);
    if (!allowed.has(key)) throw new ActionableError(`Unknown option --${key} for ${command}.`);
    if (key === 'dry-run') {
      opts.dryRun = true;
      continue;
    }
    const value = argv[++i];
    if (value === undefined || value.startsWith('--')) throw new ActionableError(`Option --${key} needs a value.`);
    opts[key === 'notes-file' ? 'notesFile' : key] = value;
  }

  if (!opts.version || !VERSION_RE.test(opts.version)) {
    throw new ActionableError(`Invalid --version ${JSON.stringify(opts.version ?? '')}; expected X.Y.Z.`);
  }
  opts.file = opts.file || 'CHANGELOG.md';

  if (command === 'upsert') {
    if (!opts.date || !DATE_RE.test(opts.date)) {
      throw new ActionableError(`Invalid --date ${JSON.stringify(opts.date ?? '')}; expected YYYY-MM-DD.`);
    }
    if (!opts.notesFile) throw new ActionableError('upsert requires --notes-file <path>.');
  }

  return opts;
}

// Locate `## [X.Y.Z]` and its verbatim lines (up to the next `## ` heading).
export function findSection(text, version) {
  const newline = text.includes('\r\n') ? '\r\n' : '\n';
  const lines = text.split(newline);
  const headerRe = new RegExp(`^##\\s+\\[${escapeRegExp(version)}\\](?:\\s|$)`);
  const start = lines.findIndex((line) => headerRe.test(line));
  if (start === -1) return null;
  let end = lines.length;
  for (let i = start + 1; i < lines.length; i++) {
    if (/^##\s+/.test(lines[i])) {
      end = i;
      break;
    }
  }
  return { start, end, lines: lines.slice(start, end), newline, allLines: lines };
}

// Heading lines alone do not count as section content.
export function sectionHasContent(section) {
  return section.lines.slice(1).some((line) => {
    const trimmed = line.trim();
    return trimmed !== '' && !/^###\s+/.test(trimmed);
  });
}

// Parse GitHub UI release notes bullets and the workflow's PR bullet fallback.
// Drops `by @user in <url>`, `New Contributors`, `Full Changelog`, and markdown links.
export function parseNotes(text) {
  const entries = [];
  let inIgnoredSection = false;

  for (const rawLine of text.split(/\r?\n/)) {
    const line = rawLine.trimEnd();
    const heading = line.match(/^\s{0,3}#{1,6}\s+(.*)$/);
    if (heading) {
      inIgnoredSection = /^(new contributors?|full changelog)\b/i.test(heading[1].trim());
      continue;
    }
    if (inIgnoredSection) continue;
    if (/\*{0,2}full changelog\b/i.test(line)) continue;

    const bullet = line.match(/^\s*[-*+]\s+(.*)$/);
    if (!bullet) continue;
    let entry = bullet[1].trim();
    if (!entry || /^\*{0,2}full changelog\b/i.test(entry)) continue;

    // GitHub auto-generated: "by @user in <url>"; fallback PR list: "by @user".
    entry = entry.replace(/\s+by\s+@[A-Za-z0-9-]+\s+in\s+\S+\s*$/i, '');
    entry = entry.replace(/\s+by\s+@[A-Za-z0-9-]+\s*$/i, '');

    // `* [Title](<url>)` -> `Title`.
    const link = entry.match(/^\[([^\]]+)\]\((?:<[^>]+>|\S+)\)$/);
    if (link) entry = link[1];

    entry = entry.trim();
    if (entry) entries.push(entry);
  }

  return entries;
}

// Case-insensitive, word-bounded keyword mapping. Precedence: Breaking, Added,
// Fixed, Removed, then Changed. Titles are never rewritten when rendered.
export function categorize(title) {
  const text = title.toLowerCase();
  if (/\bbreaking\b/.test(text) || text.includes('!:')) return 'Breaking';
  if (/\b(feat|feats|add|adds|added|new|support|supports|supported|introduce|introduces|introduced)\b/.test(text)) return 'Added';
  if (/\b(fix|fixes|fixed|bug|bugs|bugfix|bugfixes|hotfix|hotfixes|resolve|resolves|resolved|correct|corrects|corrected)\b/.test(text)) return 'Fixed';
  if (/\b(remove|removes|removed|delete|deletes|deleted|drop|drops|dropped|deprecat|deprecates|deprecated|deprecation)\b/.test(text)) return 'Removed';
  return 'Changed';
}

export function renderSection(version, date, entries) {
  const groups = new Map(SECTIONS.map((name) => [name, []]));
  for (const entry of entries) groups.get(categorize(entry)).push(entry);

  const lines = [`## [${version}] - ${date}`, ''];
  for (const name of SECTIONS) {
    const items = groups.get(name);
    if (items.length === 0) continue;
    lines.push(`### ${name}`, ...items.map((item) => `- ${item}`), '');
  }
  return lines.join('\n').replace(/\n+$/, '');
}

export function insertSection(text, sectionText) {
  const newline = text.includes('\r\n') ? '\r\n' : '\n';
  const originalLines = text.split(newline);
  const sectionLines = sectionText.split('\n');
  const idx = originalLines.findIndex((line) => /^##\s+\[/.test(line));

  const before = (idx === -1 ? originalLines : originalLines.slice(0, idx)).slice();
  while (before.length > 0 && before[before.length - 1].trim() === '') before.pop();
  const after = idx === -1 ? [] : originalLines.slice(idx);

  const result = [...before, ...(before.length > 0 ? [''] : []), ...sectionLines, ''];
  if (after.length > 0) result.push(...after);
  return result.join(newline);
}

export function upsert({ version, date, notesFile, file, dryRun, cwd = process.cwd() }) {
  const target = path.resolve(cwd, file);
  if (!fs.existsSync(target)) {
    throw new ActionableError(`Changelog file not found: ${target}. Create it or pass --file <path>.`);
  }

  const original = fs.readFileSync(target, 'utf8');
  const existing = findSection(original, version);
  if (existing) {
    return {
      changed: false,
      message: `Version ${version} already present in ${file}; existing section preserved verbatim (idempotent rerun).`,
    };
  }

  if (!notesFile) {
    throw new ActionableError(`No --notes-file given. Provide release notes to build the ${version} section.`);
  }
  const notesPath = path.resolve(cwd, notesFile);
  if (!fs.existsSync(notesPath)) throw new ActionableError(`Notes file not found: ${notesPath}.`);

  const entries = parseNotes(fs.readFileSync(notesPath, 'utf8'));
  if (entries.length === 0) {
    throw new ActionableError(
      `No changelog entries parsed from ${notesFile}. Supply release notes with '* ' or '- ' bullets ` +
      `(or fix the previous-tag→tag PR fallback), then rerun: node scripts/changelog.mjs upsert --version ${version} --date <YYYY-MM-DD> --notes-file <path> --file ${file}`,
    );
  }

  const section = renderSection(version, date, entries);
  const updated = insertSection(original, section);
  if (!dryRun) fs.writeFileSync(target, updated);

  return {
    changed: true,
    dryRun: Boolean(dryRun),
    entries,
    section,
    message: dryRun
      ? `DRY RUN: would insert the ${version} section above existing versions (${entries.length} entries). Nothing written.`
      : `Inserted the ${version} section above existing versions (${entries.length} entries).`,
  };
}

export function checkSection({ version, file, cwd = process.cwd() }) {
  const target = path.resolve(cwd, file);
  if (!fs.existsSync(target)) throw new ActionableError(`Changelog file not found: ${target}.`);

  const section = findSection(fs.readFileSync(target, 'utf8'), version);
  if (!section) {
    throw new ActionableError(
      `Missing CHANGELOG section for ${version} in ${file}. Run: node scripts/changelog.mjs upsert ` +
      `--version ${version} --date <YYYY-MM-DD> --notes-file <path> --file ${file}`,
    );
  }
  if (!sectionHasContent(section)) {
    throw new ActionableError(
      `CHANGELOG section for ${version} in ${file} is empty. Add entries under Added/Changed/Fixed/Removed/Breaking ` +
      `or rerun: node scripts/changelog.mjs upsert --version ${version} --date <YYYY-MM-DD> --notes-file <path> --file ${file}`,
    );
  }
  return { ok: true, message: `CHANGELOG section for ${version} in ${file} is present and non-empty.` };
}

function main() {
  let opts;
  try {
    opts = parseArgs(process.argv.slice(2));
  } catch (err) {
    console.error(`ERROR: ${err.message}`);
    console.error(usage());
    process.exit(2);
  }

  try {
    if (opts.command === 'upsert') {
      const result = upsert(opts);
      console.log(`[${result.dryRun ? 'DRY RUN' : 'OK'}] ${result.message}`);
      if (result.changed) {
        console.log('--- proposed section ---');
        console.log(result.section);
        console.log('--- parsed entries ---');
        for (const entry of result.entries) console.log(`- ${categorize(entry)}: ${entry}`);
      }
    } else {
      const result = checkSection(opts);
      console.log(`[OK] ${result.message}`);
    }
  } catch (err) {
    console.error(`ERROR: ${err.message}`);
    process.exit(1);
  }
}

const invokedDirectly = process.argv[1]
  && import.meta.url === pathToFileURL(path.resolve(process.argv[1])).href;
if (invokedDirectly) main();
