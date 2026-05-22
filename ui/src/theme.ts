// Theme resolution: the app chrome and the file tree both derive their colors
// from the active @pierre/diffs Shiki theme, so everything matches the diff.

import { resolveTheme, type ThemeRegistrationResolved } from '@pierre/diffs';
import { themeToTreeStyles } from '@pierre/trees';

export type Theme = 'light' | 'dark';

export function pierreName(t: Theme): 'pierre-light' | 'pierre-dark-soft' {
  return t === 'dark' ? 'pierre-dark-soft' : 'pierre-light';
}

const cache = new Map<string, ThemeRegistrationResolved>();

export async function loadTheme(t: Theme): Promise<ThemeRegistrationResolved> {
  const name = pierreName(t);
  const hit = cache.get(name);
  if (hit) return hit;
  const resolved = await resolveTheme(name);
  cache.set(name, resolved);
  return resolved;
}

// CSS custom properties for the app chrome (toolbar, sidebar, comment thread),
// derived from the resolved Shiki theme with sensible fallbacks.
export function appVars(theme: ThemeRegistrationResolved): Record<string, string> {
  const c = theme.colors ?? {};
  const pick = (...keys: string[]): string | undefined => {
    for (const k of keys) if (c[k]) return c[k];
    return undefined;
  };
  const dark = theme.type === 'dark';
  return {
    '--bg': theme.bg,
    '--fg': theme.fg,
    '--bg-elev':
      pick(
        'editorWidget.background',
        'editorGroupHeader.tabsBackground',
        'sideBar.background',
        'panel.background',
      ) ?? theme.bg,
    '--border':
      pick('editorWidget.border', 'panel.border', 'editorGroup.border', 'sideBar.border') ??
      (dark ? 'rgba(255,255,255,0.12)' : 'rgba(0,0,0,0.10)'),
    '--accent':
      pick('focusBorder', 'textLink.foreground', 'button.background') ??
      (dark ? '#4ea1f7' : '#268bd2'),
    '--accent-fg': pick('button.foreground') ?? (dark ? '#0b0c0e' : '#ffffff'),
    '--fg-dim': pick('descriptionForeground', 'editorLineNumber.foreground') ?? theme.fg,
    '--danger': dark ? '#f07178' : '#dc322f',
    '--resolved': dark ? '#9ece6a' : '#859900',
  };
}

// CSS custom properties for the @pierre/trees host, matching the diff theme.
export function treeVars(theme: ThemeRegistrationResolved): Record<string, string> {
  return themeToTreeStyles(theme) as Record<string, string>;
}
