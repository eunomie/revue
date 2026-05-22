// Review comments, persisted in localStorage keyed by repo + branch.
// Comments are anchored to a file, a line number, and a diff side.

export type CommentSide = 'additions' | 'deletions';

export interface Comment {
  id: string;
  file: string;
  side: CommentSide;
  lineNumber: number;
  body: string;
  resolved: boolean;
  createdAt: number;
  updatedAt: number;
}

function keyFor(repo: string, branch: string): string {
  return `revue:comments:${repo}:${branch}`;
}

export function loadComments(repo: string, branch: string): Comment[] {
  try {
    const raw = localStorage.getItem(keyFor(repo, branch));
    return raw ? (JSON.parse(raw) as Comment[]) : [];
  } catch {
    return [];
  }
}

export function saveComments(repo: string, branch: string, comments: Comment[]): void {
  localStorage.setItem(keyFor(repo, branch), JSON.stringify(comments));
}

export function newComment(
  file: string,
  side: CommentSide,
  lineNumber: number,
  body: string,
): Comment {
  const now = Date.now();
  return {
    id: `${now}-${Math.random().toString(36).slice(2, 8)}`,
    file,
    side,
    lineNumber,
    body,
    resolved: false,
    createdAt: now,
    updatedAt: now,
  };
}

// Renders all comments as a Markdown review document.
export function exportMarkdown(summary: { branch: string; base: string }, comments: Comment[]): string {
  const lines: string[] = [];
  lines.push(`# Review: ${summary.branch} (base: ${summary.base})`);
  lines.push('');
  if (comments.length === 0) {
    lines.push('_No comments._');
    return lines.join('\n');
  }

  const byFile = new Map<string, Comment[]>();
  for (const c of comments) {
    const arr = byFile.get(c.file) ?? [];
    arr.push(c);
    byFile.set(c.file, arr);
  }

  for (const [file, fileComments] of [...byFile.entries()].sort()) {
    lines.push(`## \`${file}\``);
    lines.push('');
    fileComments
      .slice()
      .sort((a, b) => a.lineNumber - b.lineNumber)
      .forEach((c) => {
        const status = c.resolved ? ' _(resolved)_' : '';
        lines.push(`- **Line ${c.lineNumber}**${status}`);
        c.body.split('\n').forEach((l) => lines.push(`  ${l}`));
        lines.push('');
      });
  }
  return lines.join('\n');
}
