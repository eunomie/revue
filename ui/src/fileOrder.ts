// Order files to match the @pierre/trees visible row order. The tree's
// path-store sorts segment-by-segment with: directories before files, and a
// natural sort that compares lowercased segments with the plain `<` operator
// (NOT localeCompare) while treating digit runs as numbers. Replicated here so
// the diff list and the tree agree exactly. Mirrors path-store's
// comparePreparedEntries / compareSegmentValues.

import type { FileStat } from './api';

type Token = string | number;
interface SortKey {
  lower: string;
  tokens: Token[];
}

function isDigit(code: number): boolean {
  return code >= 48 && code <= 57;
}

function createSortKey(value: string): SortKey {
  const lower = value.toLowerCase();
  const tokens: Token[] = [];
  let start = 0;
  let i = 0;
  while (i < lower.length) {
    while (i < lower.length && !isDigit(lower.charCodeAt(i))) i += 1;
    if (i >= lower.length) break;
    if (i > start) tokens.push(lower.slice(start, i));
    let num = 0;
    while (i < lower.length && isDigit(lower.charCodeAt(i))) {
      num = num * 10 + (lower.charCodeAt(i) - 48);
      i += 1;
    }
    tokens.push(num);
    start = i;
  }
  if (start < lower.length || tokens.length === 0) tokens.push(lower.slice(start));
  return { lower, tokens };
}

function compareKeys(a: SortKey, b: SortKey): number {
  if (
    a.tokens.length === 1 &&
    b.tokens.length === 1 &&
    typeof a.tokens[0] === 'string' &&
    typeof b.tokens[0] === 'string'
  ) {
    if (a.lower === b.lower) return 0;
    return a.lower < b.lower ? -1 : 1;
  }
  const n = Math.min(a.tokens.length, b.tokens.length);
  for (let i = 0; i < n; i++) {
    const l = a.tokens[i];
    const r = b.tokens[i];
    if (l === r) continue;
    if (typeof l === 'number' && typeof r === 'number') return l < r ? -1 : 1;
    const ls = String(l);
    const rs = String(r);
    if (ls !== rs) return ls < rs ? -1 : 1;
  }
  if (a.tokens.length !== b.tokens.length) return a.tokens.length < b.tokens.length ? -1 : 1;
  if (a.lower !== b.lower) return a.lower < b.lower ? -1 : 1;
  return 0;
}

const keyCache = new Map<string, SortKey>();
function keyFor(seg: string): SortKey {
  let k = keyCache.get(seg);
  if (!k) {
    k = createSortKey(seg);
    keyCache.set(seg, k);
  }
  return k;
}

function compareSegments(left: string, right: string): number {
  const c = compareKeys(keyFor(left), keyFor(right));
  if (c !== 0) return c;
  if (left === right) return 0;
  return left < right ? -1 : 1;
}

// Compare two file paths as the tree would order their leaf rows. A non-terminal
// segment is a directory; directories sort before files at the same level.
function comparePaths(aSegs: string[], bSegs: string[]): number {
  const shared = Math.min(aSegs.length, bSegs.length);
  for (let d = 0; d < shared; d++) {
    const ls = aSegs[d];
    const rs = bSegs[d];
    if (ls === rs) continue;
    const leftIsDir = d !== aSegs.length - 1;
    const rightIsDir = d !== bSegs.length - 1;
    if (leftIsDir !== rightIsDir) return leftIsDir ? -1 : 1;
    return compareSegments(ls, rs);
  }
  if (aSegs.length !== bSegs.length) return aSegs.length < bSegs.length ? -1 : 1;
  return 0;
}

export function orderFilesLikeTree(files: FileStat[]): FileStat[] {
  const segs = new Map(files.map((f) => [f.path, f.path.split('/')]));
  return [...files].sort((a, b) => comparePaths(segs.get(a.path)!, segs.get(b.path)!));
}
