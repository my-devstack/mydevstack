#!/usr/bin/env node
// Dependency-free markdown relative-link + anchor checker for docs/.
// Uses only Node builtins (fs, path, url).

import fs from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';

const scriptDir = path.dirname(fileURLToPath(import.meta.url));
const rootDir = path.resolve(scriptDir, '..');
const docsDir = path.join(rootDir, 'docs');

function walkMarkdown(dir) {
  const out = [];
  for (const entry of fs.readdirSync(dir, { withFileTypes: true })) {
    const full = path.join(dir, entry.name);
    if (entry.isDirectory()) {
      out.push(...walkMarkdown(full));
    } else if (entry.isFile() && /\.md$/i.test(entry.name)) {
      out.push(full);
    }
  }
  return out;
}

// Remove inline code spans from a line, respecting backtick run lengths.
function stripInlineCode(line) {
  let result = '';
  let i = 0;
  while (i < line.length) {
    if (line[i] !== '`') {
      result += line[i];
      i++;
      continue;
    }
    let run = 0;
    while (line[i + run] === '`') run++;
    const fence = '`'.repeat(run);
    const close = line.indexOf(fence, i + run);
    if (close === -1) {
      result += line.slice(i);
      break;
    }
    // Replace the code span with spaces (preserve offsets/line semantics).
    result += ' '.repeat(close + run - i);
    i = close + run;
  }
  return result;
}

// Split markdown into lines that are outside fenced code blocks.
function nonFenceLines(text) {
  const lines = text.split(/\r?\n/);
  const out = [];
  let fence = null; // { char, len }
  for (let idx = 0; idx < lines.length; idx++) {
    const line = lines[idx];
    if (fence) {
      const m = line.match(/^\s{0,3}(`+|~+)\s*$/);
      if (m && m[1][0] === fence.char && m[1].length >= fence.len) {
        fence = null;
      }
      continue;
    }
    const open = line.match(/^\s{0,3}(`{3,}|~{3,})/);
    if (open) {
      fence = { char: open[1][0], len: open[1].length };
      continue;
    }
    out.push({ line, lineNo: idx + 1 });
  }
  return out;
}

// GitHub-style heading slug.
function headingSlug(text) {
  // Strip markdown links/images to their visible text.
  let heading = text
    .replace(/!?\[([^\]]*)\]\([^)]*\)/g, '$1')
    .replace(/<[^>]+>/g, '')
    .replace(/`+/g, '')
    .trim();
  // Strip trailing closing hashes.
  heading = heading.replace(/\s+#+\s*$/, '').trim();
  return heading
    .toLowerCase()
    .replace(/[^\p{L}\p{N}\s_-]/gu, '')
    .replace(/\s/g, '-');
}

// Extract heading slugs from markdown, handling GitHub duplicate suffixes (-1, -2, ...).
function collectSlugs(markdownText) {
  const slugs = new Set();
  for (const { line } of nonFenceLines(markdownText)) {
    const m = line.match(/^\s{0,3}#{1,6}\s+(.*)$/);
    if (!m) continue;
    const base = headingSlug(m[1]);
    if (!base) continue;
    // GitHub suffixes duplicates with -1, -2, ... skipping collisions.
    let slug = base;
    let n = 1;
    while (slugs.has(slug)) {
      slug = `${base}-${n}`;
      n++;
    }
    slugs.add(slug);
  }
  return slugs;
}

function extractLinks(line) {
  const links = [];
  const re = /!?\[[^\]]*\]\(\s*(<[^>]*>|[^)\s]+)(?:\s+["'][^"']*["'])?\s*\)/g;
  let m;
  while ((m = re.exec(line)) !== null) {
    links.push(m[1].replace(/^<|>$/g, ''));
  }
  return links;
}

const files = walkMarkdown(docsDir);
const slugCache = new Map();

function targetSlugs(filePath) {
  if (!slugCache.has(filePath)) {
    slugCache.set(filePath, collectSlugs(fs.readFileSync(filePath, 'utf8')));
  }
  return slugCache.get(filePath);
}

const failures = [];
let linkCount = 0;

for (const file of files) {
  const relFile = path.relative(rootDir, file);
  const text = fs.readFileSync(file, 'utf8');
  const lines = nonFenceLines(text);

  for (const { line: rawLine, lineNo } of lines) {
    const line = stripInlineCode(rawLine);
    for (const rawTarget of extractLinks(line)) {
      const target = rawTarget.trim();
      if (!target) continue;
      if (/^[a-zA-Z][a-zA-Z0-9+.-]*:/.test(target)) continue; // http(s), mailto, etc.
      if (target.startsWith('//')) continue;

      linkCount++;

      if (target.startsWith('#')) {
        // Same-file anchor: validate against current file's heading slugs.
        let anchor;
        try {
          anchor = decodeURIComponent(target.slice(1));
        } catch {
          failures.push(`${relFile}:${lineNo} -> ${target} (invalid anchor encoding)`);
          continue;
        }
        if (!anchor) continue; // bare "#"
        if (!targetSlugs(file).has(anchor)) {
          failures.push(`${relFile}:${lineNo} -> ${target} (missing anchor)`);
        }
        continue;
      }

      const hashIndex = target.indexOf('#');
      const filePart = hashIndex === -1 ? target : target.slice(0, hashIndex);
      const anchorPart = hashIndex === -1 ? '' : target.slice(hashIndex + 1);

      let decodedPath;
      try {
        decodedPath = decodeURIComponent(filePart);
      } catch {
        failures.push(`${relFile}:${lineNo} -> ${target} (invalid URL encoding)`);
        continue;
      }

      const resolved = path.resolve(path.dirname(file), decodedPath);
      if (!fs.existsSync(resolved)) {
        failures.push(`${relFile}:${lineNo} -> ${target} (missing target ${path.relative(rootDir, resolved)})`);
        continue;
      }

      if (!anchorPart) continue;

      const stat = fs.statSync(resolved);
      if (!stat.isFile() || !/\.(md|markdown)$/i.test(resolved)) {
        // Anchors on non-markdown targets: file existence already verified.
        continue;
      }

      let anchor;
      try {
        anchor = decodeURIComponent(anchorPart);
      } catch {
        failures.push(`${relFile}:${lineNo} -> ${target} (invalid anchor encoding)`);
        continue;
      }

      const slugs = targetSlugs(resolved);
      if (!slugs.has(anchor)) {
        failures.push(`${relFile}:${lineNo} -> ${target} (missing anchor #${anchor})`);
      }
    }
  }
}

if (failures.length > 0) {
  for (const failure of failures) console.error(`BROKEN LINK: ${failure}`);
  console.error(`FAIL: ${failures.length} broken link(s) across ${files.length} markdown file(s).`);
  process.exit(1);
}

console.log(`OK: checked ${linkCount} relative link(s) across ${files.length} markdown file(s) under docs/.`);
