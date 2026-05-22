import { useEffect, useRef } from 'react';
import { FileTree, useFileTree } from '@pierre/trees/react';
import type { GitStatusEntry } from '@pierre/trees';
import { gitStatusForTree, type FileStat } from '../api';

interface Props {
  files: FileStat[];
  treeStyles: Record<string, string>;
  onSelect(path: string): void;
}

export function FileTreePane({ files, treeStyles, onSelect }: Props) {
  const paths = files.map((f) => f.path);
  const gitStatus: GitStatusEntry[] = files.map((f) => ({
    path: f.path,
    status: gitStatusForTree(f.status),
  }));

  // Refs so the (once-created) model's listener always sees current data.
  const pathSetRef = useRef<Set<string>>(new Set(paths));
  const onSelectRef = useRef(onSelect);
  onSelectRef.current = onSelect;

  const { model } = useFileTree({
    paths,
    gitStatus,
    search: true,
    initialExpansion: 'open',
    flattenEmptyDirectories: true,
    onSelectionChange: (selected: readonly string[]) => {
      const target = [...selected].reverse().find((p) => pathSetRef.current.has(p));
      if (target) onSelectRef.current(target);
    },
  });

  // The model is created once; push path/status updates imperatively when the
  // active file set changes (e.g. switching commits in commit-by-commit mode).
  const pathsKey = paths.join('\n');
  useEffect(() => {
    pathSetRef.current = new Set(paths);
    model.resetPaths(paths);
    model.setGitStatus(gitStatus);
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [pathsKey]);

  return (
    <FileTree
      model={model}
      style={{ height: '100%', ...treeStyles }}
      header={<strong style={{ fontSize: 12, padding: '4px 6px' }}>Changed files</strong>}
    />
  );
}
