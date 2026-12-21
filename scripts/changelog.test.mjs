import test from 'node:test';
import assert from 'node:assert/strict';
import { spawnSync } from 'node:child_process';
import fs from 'node:fs';
import os from 'node:os';
import path from 'node:path';
import { fileURLToPath } from 'node:url';

import { categorize, parseNotes } from './changelog.mjs';

const rootDir = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '..');
const script = path.join(rootDir, 'scripts', 'changelog.mjs');
const sampleNotes = path.join(rootDir, 'scripts', 'fixtures', 'release-notes-sample.md');

function run(args) {
  return spawnSync(process.execPath, [script, ...args], { cwd: rootDir, encoding: 'utf8' });
}

function tempCase(t, changelogText, notesText) {
  const dir = fs.mkdtempSync(path.join(os.tmpdir(), 'changelog-test-'));
  t.after(() => fs.rmSync(dir, { recursive: true, force: true }));
  const file = path.join(dir, 'CHANGELOG.md');
  fs.writeFileSync(file, changelogText);
  const notesFile = path.join(dir, 'notes.md');
  fs.writeFileSync(notesFile, notesText ?? '');
  return { dir, file, notesFile };
}

const UI_NOTES = `## What's Changed

* feat: add shiny thing by @alice in https://github.com/o/r/pull/1
* fix: correct bug by @bob in https://github.com/o/r/pull/2
* docs: refresh guide by @carol in https://github.com/o/r/pull/3

## New Contributors

* @alice made their first contribution in https://github.com/o/r/pull/1

**Full Changelog**: https://github.com/o/r/compare/v1.18.0...v1.19.0
`;

const BASE = '# Changelog\n\nPreamble line.\n\n## [1.18.0] - 2026-12-17\n\n### Added\n- old entry\n';

test('upsert inserts new version at top with non-empty categorized subsections in order', (t) => {
  const { file, notesFile } = tempCase(t, BASE, UI_NOTES);
  const result = run([
    'upsert', '--version', '1.19.0', '--date', '2026-12-21',
    '--notes-file', notesFile, '--file', file,
  ]);

  assert.equal(result.status, 0, result.stderr);
  const text = fs.readFileSync(file, 'utf8');
  assert.ok(text.indexOf('## [1.19.0] - 2026-12-21') < text.indexOf('## [1.18.0]'));

  const section = text.slice(text.indexOf('## [1.19.0]'), text.indexOf('## [1.18.0]'));
  assert.ok(section.includes('### Added\n- feat: add shiny thing'));
  assert.ok(section.includes('### Changed\n- docs: refresh guide'));
  assert.ok(section.includes('### Fixed\n- fix: correct bug'));
  assert.ok(section.indexOf('### Added') < section.indexOf('### Changed'));
  assert.ok(section.indexOf('### Changed') < section.indexOf('### Fixed'));
  assert.ok(!section.includes('### Removed'));
  assert.ok(!section.includes('### Breaking'));
  assert.ok(!section.includes('by @'), 'author suffixes stripped');
  assert.ok(!section.includes('Full Changelog'), 'meta lines ignored');
  assert.ok(text.includes('## [1.18.0] - 2026-12-17\n\n### Added\n- old entry\n'), 'old section verbatim');
});

test('upsert preserves an existing version section verbatim', (t) => {
  const original = '# Changelog\n\n## [1.18.0] - 2026-12-17\n\n### Added\n- curated entry\n\n### Fixed\n- curated fix\n';
  const { file } = tempCase(t, original);
  const result = run([
    'upsert', '--version', '1.18.0', '--date', '2026-12-21',
    '--notes-file', sampleNotes, '--file', file,
  ]);

  assert.equal(result.status, 0, result.stderr);
  assert.equal(fs.readFileSync(file, 'utf8'), original);
  assert.match(result.stdout, /preserved verbatim/);
});

test('second upsert for same version is a no-op (idempotent rerun)', (t) => {
  const { file, notesFile } = tempCase(t, BASE, UI_NOTES);
  const args = [
    'upsert', '--version', '1.19.0', '--date', '2026-12-21',
    '--notes-file', notesFile, '--file', file,
  ];

  assert.equal(run(args).status, 0);
  const afterFirst = fs.readFileSync(file, 'utf8');
  const second = run(args);
  assert.equal(second.status, 0, second.stderr);
  assert.equal(fs.readFileSync(file, 'utf8'), afterFirst);
  assert.match(second.stdout, /preserved verbatim/);
});

test('check fails actionably when version section is missing', (t) => {
  const { file } = tempCase(t, BASE);
  const result = run(['check', '--version', '9.9.9', '--file', file]);

  assert.equal(result.status, 1);
  assert.match(result.stderr, /Missing CHANGELOG section for 9\.9\.9/);
  assert.match(result.stderr, /node scripts\/changelog\.mjs upsert/);
});

test('check fails actionably when version section is empty', (t) => {
  const { file } = tempCase(t, '# Changelog\n\n## [9.9.9] - 2026-12-21\n\n### Added\n\n## [1.18.0] - 2026-12-17\n\n- old\n');
  const result = run(['check', '--version', '9.9.9', '--file', file]);

  assert.equal(result.status, 1);
  assert.match(result.stderr, /empty/);
  assert.match(result.stderr, /node scripts\/changelog\.mjs upsert/);
});

test('dry-run prints proposed section and writes nothing', (t) => {
  const { file } = tempCase(t, BASE);
  const result = run([
    'upsert', '--version', '9.9.9', '--date', '2026-12-21',
    '--notes-file', sampleNotes, '--file', file, '--dry-run',
  ]);

  assert.equal(result.status, 0, result.stderr);
  assert.match(result.stdout, /DRY RUN/);
  assert.match(result.stdout, /## \[9\.9\.9\] - 2026-12-21/);
  assert.match(result.stdout, /- feat: add Keep-a-Changelog automation for release tags/);
  assert.equal(fs.readFileSync(file, 'utf8'), BASE);
});

test('parseNotes strips GitHub UI suffixes, ignores New Contributors/Full Changelog, parses PR bullets', () => {
  assert.deepEqual(parseNotes(UI_NOTES), [
    'feat: add shiny thing',
    'fix: correct bug',
    'docs: refresh guide',
  ]);

  assert.deepEqual(parseNotes(`## Changes

### Pull Requests

* [Add widget](<https://github.com/o/r/pull/9>) by @alice
* [Drop legacy flag](<https://github.com/o/r/pull/10>) by @bob

**Full Changelog**: https://github.com/o/r/compare/v1.18.0...v1.19.0
`), ['Add widget', 'Drop legacy flag']);
});

test('categorize maps heuristics case-insensitively with Breaking precedence', () => {
  const cases = [
    ['BREAKING CHANGE: drop legacy API', 'Breaking'],
    ['feat!: remove old flag', 'Breaking'],
    ['ADD new support for lambda', 'Added'],
    ['Introduce config reload', 'Added'],
    ['Support custom region', 'Added'],
    ['fix hotfix resolve correct', 'Fixed'],
    ['BUG: wrong bucket', 'Fixed'],
    ['Remove deprecated flag', 'Removed'],
    ['delete old route', 'Removed'],
    ['Drop legacy endpoint', 'Removed'],
    ['Update documentation', 'Changed'],
  ];
  for (const [title, expected] of cases) {
    assert.equal(categorize(title), expected, `${title} -> ${expected}`);
  }
});

test('upsert fails actionably when notes contain no parseable entries', (t) => {
  const { file, notesFile } = tempCase(t, BASE, '## New Contributors\n\n* @alice first contribution in https://github.com/o/r/pull/1\n\n**Full Changelog**: https://github.com/o/r/compare/v1...v2\n');
  const result = run([
    'upsert', '--version', '9.9.9', '--date', '2026-12-21',
    '--notes-file', notesFile, '--file', file,
  ]);

  assert.equal(result.status, 1);
  assert.match(result.stderr, /No changelog entries parsed/);
  assert.match(result.stderr, /upsert/);
  assert.equal(fs.readFileSync(file, 'utf8'), BASE);
});

test('real CHANGELOG.md passes check for released 1.18.0', () => {
  const result = run(['check', '--version', '1.18.0', '--file', 'CHANGELOG.md']);
  assert.equal(result.status, 0, result.stderr);
  assert.match(result.stdout, /present and non-empty/);
});
