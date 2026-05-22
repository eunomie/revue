import { useState } from 'react';
import { marked } from 'marked';
import type { Comment } from '../comments';

function md(body: string): string {
  return marked.parse(body, { async: false }) as string;
}

interface Props {
  comments: Comment[];
  isDraft: boolean;
  editingId: string | null;
  onSubmitDraft(body: string): void;
  onCancelDraft(): void;
  onStartEdit(id: string): void;
  onCancelEdit(): void;
  onSaveEdit(id: string, body: string): void;
  onDelete(id: string): void;
  onToggleResolve(id: string): void;
}

function Editor({
  initial,
  submitLabel,
  onSubmit,
  onCancel,
}: {
  initial: string;
  submitLabel: string;
  onSubmit(body: string): void;
  onCancel(): void;
}) {
  const [value, setValue] = useState(initial);
  return (
    <div className="comment-form">
      <textarea
        autoFocus
        placeholder="Leave a comment (Markdown supported)…  ⌘/Ctrl+Enter to submit"
        value={value}
        onChange={(e) => setValue(e.target.value)}
        onKeyDown={(e) => {
          if ((e.metaKey || e.ctrlKey) && e.key === 'Enter' && value.trim()) onSubmit(value);
          if (e.key === 'Escape') onCancel();
        }}
      />
      <div className="row">
        <button
          className="btn primary"
          disabled={!value.trim()}
          onClick={() => value.trim() && onSubmit(value)}
        >
          {submitLabel}
        </button>
        <button className="btn ghost" onClick={onCancel}>
          Cancel
        </button>
      </div>
    </div>
  );
}

export function CommentThread(props: Props) {
  const { comments, isDraft, editingId } = props;
  return (
    <div className="comment-thread">
      {comments.map((c) =>
        editingId === c.id ? (
          <Editor
            key={c.id}
            initial={c.body}
            submitLabel="Save"
            onSubmit={(body) => props.onSaveEdit(c.id, body)}
            onCancel={props.onCancelEdit}
          />
        ) : (
          <div key={c.id} className={`comment${c.resolved ? ' resolved' : ''}`}>
            <div className="comment-meta">
              <span>{new Date(c.createdAt).toLocaleString()}</span>
              {c.resolved && <span className="resolved-tag">resolved</span>}
              <span className="comment-actions">
                <button onClick={() => props.onToggleResolve(c.id)}>
                  {c.resolved ? 'reopen' : 'resolve'}
                </button>
                <button onClick={() => props.onStartEdit(c.id)}>edit</button>
                <button onClick={() => props.onDelete(c.id)}>delete</button>
              </span>
            </div>
            <div className="comment-body" dangerouslySetInnerHTML={{ __html: md(c.body) }} />
          </div>
        ),
      )}
      {isDraft && (
        <Editor
          initial=""
          submitLabel="Comment"
          onSubmit={props.onSubmitDraft}
          onCancel={props.onCancelDraft}
        />
      )}
    </div>
  );
}
