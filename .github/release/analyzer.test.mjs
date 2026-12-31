import assert from 'node:assert/strict';
import { test } from 'node:test';

import { analyzeCommits } from './analyzer.mjs';

const commits = (...messages) => ({
  commits: messages.map((message) => ({ message })),
});

test('feat bumps minor', async () => {
  assert.equal(await analyzeCommits({}, commits('feat: Add the release flow')), 'minor');
});

test('breaking header bumps major', async () => {
  assert.equal(
    await analyzeCommits({}, commits('feat!: Replace the chunk schema')),
    'major',
  );
});

test('breaking note bumps major', async () => {
  assert.equal(
    await analyzeCommits({}, commits('fix: Repair ingest\n\nBREAKING CHANGE: contract changes')),
    'major',
  );
});

test('non-feature conventional types bump patch', async () => {
  for (const type of ['fix', 'perf', 'docs', 'ci', 'chore', 'refactor', 'test', 'build', 'revert']) {
    assert.equal(await analyzeCommits({}, commits(`${type}: Change one thing`)), 'patch', type);
  }
});

test('highest level across commits wins', async () => {
  assert.equal(
    await analyzeCommits({}, commits('docs: Update notes', 'feat: Add a view', 'fix: Tidy it')),
    'minor',
  );
});

test('merge and non-conventional commits release nothing', async () => {
  assert.equal(
    await analyzeCommits({}, commits('Merge branch main', 'V0B F02 T08 S1 Do the thing.')),
    undefined,
  );
});

test('unknown type releases nothing', async () => {
  assert.equal(await analyzeCommits({}, commits('wip: Try something')), undefined);
});

test('dependabot bumps and dependency chores release nothing', async () => {
  assert.equal(
    await analyzeCommits(
      {},
      commits(
        'Bump actions/download-artifact from 5.0.0 to 8.0.2',
        'build(deps): bump actions/upload-artifact from 6.0.0 to 7.0.0',
        'chore(deps): bump github.com/example/pkg from 1.0.0 to 1.0.1',
      ),
    ),
    undefined,
  );
});

test('explicit skip release token releases nothing', async () => {
  assert.equal(
    await analyzeCommits({}, commits('fix: Adjust the footer\n\n[skip release]')),
    undefined,
  );
});

test('a debug fix releases a patch, because the repo ships fixes that way', async () => {
  assert.equal(
    await analyzeCommits(
      {},
      commits('debug: Price the shipped chain GLM hop so a release image starts.'),
    ),
    'patch',
  );
});
