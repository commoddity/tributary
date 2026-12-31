const TEMPLATE = /^([a-z]+)(?:\([^)]+\))?(!)?: \S/;
const BREAKING_NOTE = /(?:^|\n)BREAKING(?: CHANGE|-CHANGE):/;
const TYPES = new Set([
  'feat',
  'fix',
  'perf',
  'docs',
  'ci',
  'chore',
  'refactor',
  'test',
  'build',
  'revert',
  'debug',
]);
const RANK = { patch: 1, minor: 2, major: 3 };

function classify(message) {
  const trimmed = (message ?? '').trim();
  if (!trimmed || trimmed.startsWith('Merge ')) return null;
  if (/\[skip release\]/i.test(trimmed)) return null;
  const header = trimmed.split('\n', 1)[0];
  if (/^Bump\b/.test(header)) return null;
  const match = TEMPLATE.exec(header);
  if (!match) return null;
  const [, type, bang] = match;
  if (!TYPES.has(type)) return null;
  if (bang || BREAKING_NOTE.test(trimmed)) return 'major';
  if (type === 'feat') return 'minor';
  if (type === 'chore' || type === 'build') {
    if (/\(deps\)/.test(match[0])) return null;
    return 'patch';
  }
  return 'patch';
}

export async function analyzeCommits(pluginConfig, context) {
  let highest = null;
  for (const commit of context.commits ?? []) {
    const level = classify(commit.message);
    if (!level) continue;
    if (!highest || RANK[level] > RANK[highest]) highest = level;
    if (highest === 'major') break;
  }
  return highest ?? undefined;
}
