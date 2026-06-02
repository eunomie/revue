// API client + shared types mirroring the Go backend (internal/models).

export interface FileStat {
  path: string;
  status: string; // "M" | "A" | "D" | "R"
  additions: number;
  deletions: number;
  oldPath?: string;
}

export interface Commit {
  sha: string;
  short: string;
  subject: string;
  author: string;
}

export const STAGED_SHA = ':staged:';
export const WORKTREE_SHA = ':worktree:';

export function isPseudoCommit(sha: string): boolean {
  return sha === STAGED_SHA || sha === WORKTREE_SHA;
}

export interface Summary {
  repoPath: string;
  branch: string;
  base: string;
  headSHA: string;
  baseSHA: string;
  commits: Commit[];
  files: FileStat[];
}

export interface CommitDetail {
  sha: string;
  short: string;
  subject: string;
  body: string;
  author: string;
  date: string; // ISO 8601
  files: FileStat[];
}

export async function fetchCommit(sha: string): Promise<CommitDetail> {
  const res = await fetch(`/api/commit?sha=${encodeURIComponent(sha)}`);
  if (!res.ok) throw new Error(`commit: ${res.status} ${await res.text()}`);
  return res.json();
}

export async function fetchSummary(): Promise<Summary> {
  const res = await fetch('/api/summary');
  if (!res.ok) throw new Error(`summary: ${res.status} ${await res.text()}`);
  return res.json();
}

export async function fetchPatch(file: string, commits?: string[]): Promise<string> {
  const params = new URLSearchParams({ file });
  if (commits && commits.length) params.set('commits', commits.join(','));
  const res = await fetch(`/api/patch?${params}`);
  if (!res.ok) throw new Error(`patch: ${res.status} ${await res.text()}`);
  return res.text();
}

// Maps git's short status code to the @pierre/trees GitStatus vocabulary.
export function gitStatusForTree(
  status: string,
): 'added' | 'deleted' | 'modified' | 'renamed' | 'untracked' {
  switch (status) {
    case 'A':
      return 'added';
    case 'D':
      return 'deleted';
    case 'R':
      return 'renamed';
    case '?':
      return 'untracked';
    default:
      return 'modified';
  }
}
