import { useMemo } from 'react';
import { PatchDiff } from '@pierre/diffs/react';
import type { DiffLineAnnotation, SelectedLineRange } from '@pierre/diffs';
import type { FileStat } from '../api';
import type { Comment, CommentSide } from '../comments';
import { pierreName } from '../theme';
import { CommentThread } from './CommentThread';

export interface DraftTarget {
  side: CommentSide;
  lineNumber: number;
}

interface AnnoMeta {
  comments: Comment[];
  isDraft: boolean;
}

interface Props {
  file: FileStat;
  patch: string | null;
  patchError: string | null;
  diffStyle: 'split' | 'unified';
  theme: 'light' | 'dark';
  comments: Comment[];
  draft: DraftTarget | null;
  editingId: string | null;
  reviewed: boolean;
  onToggleReviewed(): void;
  collapsed: boolean;
  onToggleCollapsed(): void;
  stickyHeader: boolean;
  highlight: { side: CommentSide; lineNumber: number } | null;
  onStartDraft(t: DraftTarget): void;
  onCancelDraft(): void;
  onSubmitDraft(body: string): void;
  onStartEdit(id: string): void;
  onCancelEdit(): void;
  onSaveEdit(id: string, body: string): void;
  onDelete(id: string): void;
  onToggleResolve(id: string): void;
}

function key(side: string, line: number): string {
  return `${side}:${line}`;
}

export function FileDiffCard(props: Props) {
  const { file, patch, patchError, diffStyle, theme, comments, draft, reviewed, collapsed, stickyHeader, highlight } =
    props;

  const lineAnnotations = useMemo<DiffLineAnnotation<AnnoMeta>[]>(() => {
    const groups = new Map<string, Comment[]>();
    for (const c of comments) {
      const k = key(c.side, c.lineNumber);
      const arr = groups.get(k) ?? [];
      arr.push(c);
      groups.set(k, arr);
    }
    const keys = new Set(groups.keys());
    if (draft) keys.add(key(draft.side, draft.lineNumber));

    return [...keys].map((k) => {
      const [side, lineStr] = k.split(':');
      const lineNumber = Number(lineStr);
      const isDraft = !!draft && draft.side === side && draft.lineNumber === lineNumber;
      return {
        side: side as CommentSide,
        lineNumber,
        metadata: { comments: groups.get(k) ?? [], isDraft },
      };
    });
  }, [comments, draft]);

  const options = useMemo(
    () => ({
      diffStyle,
      theme: pierreName(theme),
      lineDiffType: 'word' as const,
      stickyHeader,
      collapsed,
      lineHoverHighlight: 'line' as const,
      enableGutterUtility: true,
      onGutterUtilityClick: (range: SelectedLineRange) => {
        const side = (range.endSide ?? range.side ?? 'additions') as CommentSide;
        props.onStartDraft({ side, lineNumber: range.end });
      },
    }),
    [diffStyle, theme, collapsed, stickyHeader, props.onStartDraft],
  );

  const selectedLines = useMemo<SelectedLineRange | null>(
    () =>
      highlight
        ? { start: highlight.lineNumber, end: highlight.lineNumber, side: highlight.side }
        : null,
    [highlight],
  );

  return (
    <section className="file-card" data-file={file.path}>
      {patchError && <div className="error">Failed to load diff: {patchError}</div>}
      {!patch && !patchError && <div className="loading">Loading {file.path}…</div>}
      {patch && (
        <PatchDiff<AnnoMeta>
          patch={patch}
          options={options}
          lineAnnotations={lineAnnotations}
          selectedLines={selectedLines}
          disableWorkerPool
          renderHeaderPrefix={() => (
            <button
              className="collapse-toggle"
              title={collapsed ? 'Expand file' : 'Collapse file'}
              aria-label={collapsed ? 'Expand file' : 'Collapse file'}
              onClick={(e) => {
                e.stopPropagation();
                props.onToggleCollapsed();
              }}
            >
              {collapsed ? '▶' : '▼'}
            </button>
          )}
          renderHeaderMetadata={() => (
            <label
              className={`viewed-toggle${reviewed ? ' on' : ''}`}
              onClick={(e) => e.stopPropagation()}
            >
              <input type="checkbox" checked={reviewed} onChange={props.onToggleReviewed} />
              Viewed
            </label>
          )}
          renderAnnotation={(anno) => (
            <CommentThread
              comments={anno.metadata.comments}
              isDraft={anno.metadata.isDraft}
              editingId={props.editingId}
              onSubmitDraft={props.onSubmitDraft}
              onCancelDraft={props.onCancelDraft}
              onStartEdit={props.onStartEdit}
              onCancelEdit={props.onCancelEdit}
              onSaveEdit={props.onSaveEdit}
              onDelete={props.onDelete}
              onToggleResolve={props.onToggleResolve}
            />
          )}
        />
      )}
    </section>
  );
}
