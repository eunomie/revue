import { isPseudoCommit, STAGED_SHA, type CommitDetail } from '../api';

interface Props {
  commit: CommitDetail;
  index: number; // 0-based, oldest-first
  total: number;
  onPrev(): void;
  onNext(): void;
}

export function CommitHeader({ commit, index, total, onPrev, onNext }: Props) {
  const pseudo = isPseudoCommit(commit.sha);
  const date = !pseudo && commit.date ? new Date(commit.date).toLocaleString() : '';
  const additions = commit.files.reduce((n, f) => n + f.additions, 0);
  const deletions = commit.files.reduce((n, f) => n + f.deletions, 0);
  return (
    <div className="commit-header">
      <div className="commit-nav">
        <button className="btn" onClick={onPrev} disabled={index <= 0} title="Previous commit">
          ← Prev
        </button>
        <span className="commit-pos">
          Commit {index + 1} of {total}
        </span>
        <button className="btn" onClick={onNext} disabled={index >= total - 1} title="Next commit">
          Next →
        </button>
      </div>
      <h2 className="commit-subject">{commit.subject}</h2>
      <div className="commit-meta">
        {pseudo ? (
          <span className="commit-pill">{commit.sha === STAGED_SHA ? 'Staged' : 'Working tree'}</span>
        ) : (
          <code>{commit.short}</code>
        )}
        {!pseudo && <span>{commit.author}</span>}
        {date && <span>· {date}</span>}
        <span>
          · {commit.files.length} file{commit.files.length === 1 ? '' : 's'}{' '}
          <span className="adds">+{additions}</span> <span className="dels">−{deletions}</span>
        </span>
      </div>
      {commit.body && <pre className="commit-body">{commit.body}</pre>}
    </div>
  );
}
