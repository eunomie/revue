import { useCallback, useEffect, useMemo, useRef, useState } from 'react';
import {
  fetchCommit,
  fetchPatch,
  fetchSummary,
  type CommitDetail,
  type FileStat,
  type Summary,
} from './api';
import {
  exportMarkdown,
  loadComments,
  newComment,
  saveComments,
  type Comment,
} from './comments';
import {
  loadReviewed,
  loadReviewedByCommit,
  saveReviewed,
  saveReviewedByCommit,
  type ReviewedByCommit,
} from './reviewed';
import { orderFilesLikeTree } from './fileOrder';
import { matchesInPatch, type Match } from './search';
import { appVars, loadTheme, treeVars, type Theme } from './theme';
import { Toolbar } from './components/Toolbar';
import { FileTreePane } from './components/FileTreePane';
import { FileDiffCard, type DraftTarget } from './components/FileDiffCard';
import { CommitHeader } from './components/CommitHeader';

type DiffStyle = 'split' | 'unified';
type ViewMode = 'full' | 'commits';

function usePersistedState<T extends string>(key: string, fallback: T): [T, (v: T) => void] {
  const [value, setValue] = useState<T>(() => (localStorage.getItem(key) as T) || fallback);
  const set = useCallback(
    (v: T) => {
      localStorage.setItem(key, v);
      setValue(v);
    },
    [key],
  );
  return [value, set];
}

export function App() {
  const [summary, setSummary] = useState<Summary | null>(null);
  const [loadError, setLoadError] = useState<string | null>(null);
  const [diffStyle, setDiffStyle] = usePersistedState<DiffStyle>('revue:diffStyle', 'unified');
  const [theme, setTheme] = usePersistedState<Theme>('revue:theme', 'light');
  const [viewMode, setViewMode] = usePersistedState<ViewMode>('revue:viewMode', 'full');
  const [treeStyles, setTreeStyles] = useState<Record<string, string>>({});

  const [comments, setComments] = useState<Comment[]>([]);
  const [reviewed, setReviewed] = useState<Set<string>>(new Set());
  const [reviewedByCommit, setReviewedByCommit] = useState<ReviewedByCommit>({});
  // Explicit per-file collapse overrides (chevron). Falls back to reviewed state.
  const [collapseOverride, setCollapseOverride] = useState<Record<string, boolean>>({});
  const [draft, setDraft] = useState<{ file: string; side: DraftTarget['side']; lineNumber: number } | null>(
    null,
  );
  const [editingId, setEditingId] = useState<string | null>(null);

  // Commit-by-commit state. orderedCommits is oldest-first for natural nav.
  const [commitIndex, setCommitIndex] = useState(0);
  const [commitDetail, setCommitDetail] = useState<CommitDetail | null>(null);
  const orderedCommits = useMemo(() => (summary ? [...summary.commits].reverse() : []), [summary]);

  // Patch cache, keyed by "<commitsKey>::<path>".
  const [patches, setPatches] = useState<Record<string, { text?: string; error?: string }>>({});
  const fetchedRef = useRef<Set<string>>(new Set());

  // Search state.
  const [search, setSearch] = useState('');
  const [matchIndex, setMatchIndex] = useState(0);

  // Mobile file-tree drawer (no effect on desktop, where the sidebar is fixed).
  const [drawerOpen, setDrawerOpen] = useState(false);

  // ── Load summary, apply theme ──────────────────────────────
  useEffect(() => {
    fetchSummary().then(setSummary).catch((e) => setLoadError(String(e)));
  }, []);

  useEffect(() => {
    document.documentElement.dataset.theme = theme;
    let cancelled = false;
    loadTheme(theme).then((resolved) => {
      if (cancelled) return;
      const vars = appVars(resolved);
      for (const [k, v] of Object.entries(vars)) document.documentElement.style.setProperty(k, v);
      setTreeStyles(treeVars(resolved));
    });
    return () => {
      cancelled = true;
    };
  }, [theme]);

  useEffect(() => {
    if (summary) {
      setComments(loadComments(summary.repoPath, summary.branch));
      setReviewed(loadReviewed(summary.repoPath, summary.branch));
      setReviewedByCommit(loadReviewedByCommit(summary.repoPath, summary.branch));
    }
  }, [summary]);

  // ── Active file set + commits, driven by view mode ─────────
  const inCommitMode = viewMode === 'commits' && orderedCommits.length > 0;
  const currentCommit = inCommitMode ? orderedCommits[commitIndex] : null;
  const activeCommits = useMemo<string[]>(
    () => (currentCommit ? [currentCommit.sha] : []),
    [currentCommit],
  );
  const rawActiveFiles: FileStat[] = inCommitMode
    ? (commitDetail?.files ?? [])
    : (summary?.files ?? []);
  // Render diffs in the same depth-first order the file tree displays.
  const activeFiles = useMemo(() => orderFilesLikeTree(rawActiveFiles), [rawActiveFiles]);
  const commitsKey = activeCommits.join(',');
  const currentSha = currentCommit?.sha ?? null;

  // Reset collapse overrides and scroll back to the top (so the commit message
  // is visible) when the visible scope (mode / commit) changes.
  useEffect(() => {
    setCollapseOverride({});
    document.querySelector('.diff-scroll')?.scrollTo({ top: 0 });
  }, [viewMode, currentSha]);

  // Keep --file-scroll-margin equal to the sticky commit block's height so
  // jumping to a file leaves it visible just below the (always-on-top) block.
  useEffect(() => {
    const root = document.documentElement;
    if (!inCommitMode) {
      root.style.setProperty('--file-scroll-margin', '12px');
      return;
    }
    const el = document.querySelector('.commit-header');
    if (!el) return;
    const apply = () => root.style.setProperty('--file-scroll-margin', `${el.getBoundingClientRect().height + 16}px`);
    apply();
    const ro = new ResizeObserver(apply);
    ro.observe(el);
    return () => ro.disconnect();
  }, [inCommitMode, commitDetail]);

  // Fetch the current commit's detail when navigating.
  useEffect(() => {
    if (!currentCommit) {
      setCommitDetail(null);
      return;
    }
    let cancelled = false;
    setCommitDetail(null);
    fetchCommit(currentCommit.sha).then((d) => !cancelled && setCommitDetail(d));
    return () => {
      cancelled = true;
    };
  }, [currentCommit]);

  // Fetch patches for the active files (cached across commits/modes).
  const activePathsKey = activeFiles.map((f) => f.path).join('\n');
  useEffect(() => {
    for (const f of activeFiles) {
      const k = `${commitsKey}::${f.path}`;
      if (fetchedRef.current.has(k)) continue;
      fetchedRef.current.add(k);
      fetchPatch(f.path, activeCommits)
        .then((text) => setPatches((prev) => ({ ...prev, [k]: { text } })))
        .catch((e) => setPatches((prev) => ({ ...prev, [k]: { error: String(e) } })));
    }
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [commitsKey, activePathsKey]);

  const patchFor = useCallback(
    (path: string) => patches[`${commitsKey}::${path}`],
    [patches, commitsKey],
  );

  // ── Search across loaded patches of active files ───────────
  const matches = useMemo<Match[]>(() => {
    if (!search.trim()) return [];
    const out: Match[] = [];
    for (const f of activeFiles) {
      const p = patchFor(f.path);
      if (p?.text) out.push(...matchesInPatch(f.path, p.text, search.trim()));
    }
    return out;
  }, [search, activeFiles, patchFor]);

  useEffect(() => setMatchIndex(0), [search]);

  const activeMatch = matches.length ? matches[Math.min(matchIndex, matches.length - 1)] : null;

  // Scroll to the active match's file.
  useEffect(() => {
    if (!activeMatch) return;
    const el = document.querySelector(`[data-file="${CSS.escape(activeMatch.file)}"]`);
    el?.scrollIntoView({ behavior: 'smooth', block: 'start' });
  }, [activeMatch]);

  const stepMatch = useCallback(
    (delta: number) => {
      if (!matches.length) return;
      setMatchIndex((i) => (i + delta + matches.length) % matches.length);
    },
    [matches.length],
  );

  // ── Comments ───────────────────────────────────────────────
  const persistComments = useCallback(
    (next: Comment[]) => {
      setComments(next);
      if (summary) saveComments(summary.repoPath, summary.branch, next);
    },
    [summary],
  );

  const startDraft = useCallback((file: string, t: DraftTarget) => {
    setEditingId(null);
    setDraft({ file, side: t.side, lineNumber: t.lineNumber });
  }, []);

  const submitDraft = useCallback(
    (body: string) => {
      if (!draft) return;
      persistComments([...comments, newComment(draft.file, draft.side, draft.lineNumber, body)]);
      setDraft(null);
    },
    [draft, comments, persistComments],
  );

  const saveEdit = useCallback(
    (id: string, body: string) => {
      persistComments(comments.map((c) => (c.id === id ? { ...c, body, updatedAt: Date.now() } : c)));
      setEditingId(null);
    },
    [comments, persistComments],
  );

  const deleteComment = useCallback(
    (id: string) => persistComments(comments.filter((c) => c.id !== id)),
    [comments, persistComments],
  );

  const toggleResolve = useCallback(
    (id: string) =>
      persistComments(
        comments.map((c) => (c.id === id ? { ...c, resolved: !c.resolved, updatedAt: Date.now() } : c)),
      ),
    [comments, persistComments],
  );

  // ── Reviewed tracking (scoped to the commit in commit mode) ─
  const isReviewed = useCallback(
    (path: string) =>
      inCommitMode
        ? currentSha != null && (reviewedByCommit[currentSha] ?? []).includes(path)
        : reviewed.has(path),
    [inCommitMode, currentSha, reviewedByCommit, reviewed],
  );

  const toggleReviewed = useCallback(
    (path: string) => {
      // Toggling viewed snaps collapse back to following the reviewed state.
      setCollapseOverride((o) => {
        if (!(path in o)) return o;
        const rest = { ...o };
        delete rest[path];
        return rest;
      });
      if (inCommitMode && currentSha) {
        setReviewedByCommit((prev) => {
          const set = new Set(prev[currentSha] ?? []);
          set.has(path) ? set.delete(path) : set.add(path);
          const next = { ...prev, [currentSha]: [...set] };
          if (summary) saveReviewedByCommit(summary.repoPath, summary.branch, next);
          return next;
        });
      } else {
        setReviewed((prev) => {
          const next = new Set(prev);
          next.has(path) ? next.delete(path) : next.add(path);
          if (summary) saveReviewed(summary.repoPath, summary.branch, next);
          return next;
        });
      }
    },
    [inCommitMode, currentSha, summary],
  );

  // ── Collapse state (chevron), independent of reviewed ──────
  const isCollapsed = useCallback(
    (path: string) => (path in collapseOverride ? collapseOverride[path] : isReviewed(path)),
    [collapseOverride, isReviewed],
  );

  const toggleCollapsed = useCallback(
    (path: string) =>
      setCollapseOverride((o) => ({ ...o, [path]: !(path in o ? o[path] : isReviewed(path)) })),
    [isReviewed],
  );

  const scrollToFile = useCallback((path: string) => {
    setDrawerOpen(false);
    document
      .querySelector(`[data-file="${CSS.escape(path)}"]`)
      ?.scrollIntoView({ behavior: 'smooth', block: 'start' });
  }, []);

  const onExport = useCallback(() => {
    if (!summary) return;
    const blob = new Blob([exportMarkdown(summary, comments)], { type: 'text/markdown' });
    const url = URL.createObjectURL(blob);
    const a = document.createElement('a');
    a.href = url;
    a.download = `review-${summary.branch}.md`;
    a.click();
    URL.revokeObjectURL(url);
  }, [summary, comments]);

  if (loadError) return <div className="empty">Failed to load: {loadError}</div>;
  if (!summary) return <div className="empty">Loading…</div>;

  const reviewedActive = activeFiles.filter((f) => isReviewed(f.path)).length;
  const stats = {
    files: activeFiles.length,
    additions: activeFiles.reduce((n, f) => n + f.additions, 0),
    deletions: activeFiles.reduce((n, f) => n + f.deletions, 0),
  };

  const toolbar = (
    <Toolbar
      summary={summary}
      stats={stats}
      viewMode={viewMode}
      setViewMode={setViewMode}
      diffStyle={diffStyle}
      setDiffStyle={setDiffStyle}
      theme={theme}
      setTheme={setTheme}
      reviewedCount={reviewedActive}
      totalFiles={activeFiles.length}
      commentCount={comments.length}
      onExport={onExport}
      search={search}
      setSearch={setSearch}
      matchCount={matches.length}
      matchIndex={matchIndex}
      onPrevMatch={() => stepMatch(-1)}
      onNextMatch={() => stepMatch(1)}
      onOpenTree={() => setDrawerOpen(true)}
    />
  );

  if (summary.files.length === 0) {
    return (
      <div className="app">
        {toolbar}
        <div className="empty">No changes between {summary.base} and {summary.branch}.</div>
      </div>
    );
  }

  return (
    <div className="app">
      {toolbar}
      <div className="body">
        <aside className={`sidebar${drawerOpen ? ' open' : ''}`}>
          <div className="tree-host">
            <FileTreePane files={activeFiles} treeStyles={treeStyles} onSelect={scrollToFile} />
          </div>
        </aside>
        <div
          className={`sidebar-backdrop${drawerOpen ? ' open' : ''}`}
          onClick={() => setDrawerOpen(false)}
        />
        <main className="diff-scroll">
          {inCommitMode &&
            (commitDetail ? (
              <CommitHeader
                commit={commitDetail}
                index={commitIndex}
                total={orderedCommits.length}
                onPrev={() => setCommitIndex((i) => Math.max(0, i - 1))}
                onNext={() => setCommitIndex((i) => Math.min(orderedCommits.length - 1, i + 1))}
              />
            ) : (
              <div className="loading">Loading commit…</div>
            ))}
          {activeFiles.map((file) => {
            const p = patchFor(file.path);
            return (
              <FileDiffCard
                key={`${commitsKey}:${file.path}`}
                file={file}
                patch={p?.text ?? null}
                patchError={p?.error ?? null}
                diffStyle={diffStyle}
                theme={theme}
                comments={comments.filter((c) => c.file === file.path)}
                draft={
                  draft && draft.file === file.path
                    ? { side: draft.side, lineNumber: draft.lineNumber }
                    : null
                }
                editingId={editingId}
                reviewed={isReviewed(file.path)}
                onToggleReviewed={() => toggleReviewed(file.path)}
                collapsed={isCollapsed(file.path)}
                onToggleCollapsed={() => toggleCollapsed(file.path)}
                stickyHeader={!inCommitMode}
                highlight={
                  activeMatch && activeMatch.file === file.path
                    ? { side: activeMatch.side, lineNumber: activeMatch.lineNumber }
                    : null
                }
                onStartDraft={(t) => startDraft(file.path, t)}
                onCancelDraft={() => setDraft(null)}
                onSubmitDraft={submitDraft}
                onStartEdit={setEditingId}
                onCancelEdit={() => setEditingId(null)}
                onSaveEdit={saveEdit}
                onDelete={deleteComment}
                onToggleResolve={toggleResolve}
              />
            );
          })}
        </main>
      </div>
    </div>
  );
}
