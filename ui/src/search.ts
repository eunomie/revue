// In-diff search: scan unified-diff patch text for a query and report each
// match's file, diff side, and line number so the UI can scroll to and
// highlight it via @pierre/diffs selectedLines.

export interface Match {
  file: string;
  side: 'additions' | 'deletions';
  lineNumber: number;
  preview: string;
}

const HUNK_RE = /^@@ -(\d+)(?:,\d+)? \+(\d+)(?:,\d+)? @@/;

// Parse a single file's patch and return every line matching `query`.
export function matchesInPatch(file: string, patch: string, query: string): Match[] {
  if (!query) return [];
  const needle = query.toLowerCase();
  const out: Match[] = [];
  let oldNum = 0;
  let newNum = 0;

  for (const line of patch.split('\n')) {
    const hunk = HUNK_RE.exec(line);
    if (hunk) {
      oldNum = Number(hunk[1]);
      newNum = Number(hunk[2]);
      continue;
    }
    if (line.startsWith('diff ') || line.startsWith('index ') || line.startsWith('--- ') || line.startsWith('+++ ')) {
      continue;
    }
    const tag = line[0];
    const content = line.slice(1);
    if (tag === '+') {
      if (content.toLowerCase().includes(needle))
        out.push({ file, side: 'additions', lineNumber: newNum, preview: content.trim() });
      newNum++;
    } else if (tag === '-') {
      if (content.toLowerCase().includes(needle))
        out.push({ file, side: 'deletions', lineNumber: oldNum, preview: content.trim() });
      oldNum++;
    } else if (tag === ' ') {
      if (content.toLowerCase().includes(needle))
        out.push({ file, side: 'additions', lineNumber: newNum, preview: content.trim() });
      oldNum++;
      newNum++;
    }
  }
  return out;
}
