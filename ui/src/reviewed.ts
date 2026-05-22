// Reviewed-file tracking, persisted in localStorage per repo + branch.
// Full-diff mode tracks a flat set of paths; commit-by-commit mode tracks
// reviewed paths per commit SHA so a file's review status is tied to a commit.

function fullKey(repo: string, branch: string): string {
  return `revue:reviewed:${repo}:${branch}`;
}

function commitKey(repo: string, branch: string): string {
  return `revue:reviewed-commits:${repo}:${branch}`;
}

export function loadReviewed(repo: string, branch: string): Set<string> {
  try {
    const raw = localStorage.getItem(fullKey(repo, branch));
    return new Set<string>(raw ? (JSON.parse(raw) as string[]) : []);
  } catch {
    return new Set();
  }
}

export function saveReviewed(repo: string, branch: string, reviewed: Set<string>): void {
  localStorage.setItem(fullKey(repo, branch), JSON.stringify([...reviewed]));
}

// Per-commit reviewed paths: { [sha]: string[] }.
export type ReviewedByCommit = Record<string, string[]>;

export function loadReviewedByCommit(repo: string, branch: string): ReviewedByCommit {
  try {
    const raw = localStorage.getItem(commitKey(repo, branch));
    return raw ? (JSON.parse(raw) as ReviewedByCommit) : {};
  } catch {
    return {};
  }
}

export function saveReviewedByCommit(
  repo: string,
  branch: string,
  byCommit: ReviewedByCommit,
): void {
  localStorage.setItem(commitKey(repo, branch), JSON.stringify(byCommit));
}
