import type { Summary } from '../api';

interface Props {
  summary: Summary;
  stats: { files: number; additions: number; deletions: number };
  viewMode: 'full' | 'commits';
  setViewMode(m: 'full' | 'commits'): void;
  diffStyle: 'split' | 'unified';
  setDiffStyle(s: 'split' | 'unified'): void;
  theme: 'light' | 'dark';
  setTheme(t: 'light' | 'dark'): void;
  reviewedCount: number;
  totalFiles: number;
  commentCount: number;
  onExport(): void;
  search: string;
  setSearch(v: string): void;
  matchCount: number;
  matchIndex: number;
  onPrevMatch(): void;
  onNextMatch(): void;
  onOpenTree(): void;
}

export function Toolbar({
  summary,
  stats,
  viewMode,
  setViewMode,
  diffStyle,
  setDiffStyle,
  theme,
  setTheme,
  reviewedCount,
  totalFiles,
  commentCount,
  onExport,
  search,
  setSearch,
  matchCount,
  matchIndex,
  onPrevMatch,
  onNextMatch,
  onOpenTree,
}: Props) {
  return (
    <div className="toolbar">
      <button
        className="btn ghost tree-toggle"
        onClick={onOpenTree}
        title="Show file tree"
        aria-label="Show file tree"
      >
        ☰
      </button>
      <span className="brand">Revue</span>
      <span className="branch-info">
        <code>{summary.branch}</code>
        <span>vs</span>
        <code>{summary.base}</code>
        <span className="stats">
          · {stats.files} file{stats.files === 1 ? '' : 's'}{' '}
          <span className="adds">+{stats.additions}</span>{' '}
          <span className="dels">−{stats.deletions}</span>
        </span>
      </span>

      <div className="seg" title="Review mode">
        <button className={viewMode === 'full' ? 'active' : ''} onClick={() => setViewMode('full')}>
          Full diff
        </button>
        <button
          className={viewMode === 'commits' ? 'active' : ''}
          onClick={() => setViewMode('commits')}
        >
          Commit by commit
        </button>
      </div>

      <span className="spacer" />

      <div className="search">
        <input
          type="search"
          placeholder="Search in diffs…"
          value={search}
          onChange={(e) => setSearch(e.target.value)}
          onKeyDown={(e) => {
            if (e.key === 'Enter') (e.shiftKey ? onPrevMatch : onNextMatch)();
          }}
        />
        {search && (
          <span className="search-nav">
            <span className="count">{matchCount ? `${matchIndex + 1}/${matchCount}` : '0'}</span>
            <button className="btn ghost" onClick={onPrevMatch} disabled={!matchCount} title="Previous match">
              ↑
            </button>
            <button className="btn ghost" onClick={onNextMatch} disabled={!matchCount} title="Next match">
              ↓
            </button>
          </span>
        )}
      </div>

      <span className="reviewed-progress" title="Files marked as viewed">
        {reviewedCount}/{totalFiles} viewed
      </span>

      <div className="seg" title="Diff layout">
        <button
          className={diffStyle === 'unified' ? 'active' : ''}
          onClick={() => setDiffStyle('unified')}
        >
          Unified
        </button>
        <button
          className={diffStyle === 'split' ? 'active' : ''}
          onClick={() => setDiffStyle('split')}
        >
          Split
        </button>
      </div>

      <button
        className="btn ghost"
        title="Toggle theme"
        onClick={() => setTheme(theme === 'dark' ? 'light' : 'dark')}
      >
        {theme === 'dark' ? '☀ Light' : '☾ Dark'}
      </button>

      <button className="btn" onClick={onExport} title="Export review as Markdown">
        Export ({commentCount})
      </button>
    </div>
  );
}
