import { useCallback, useEffect, useSyncExternalStore } from 'react';
import { useMediaQuery } from './use-media-query';

export type Appearance = 'system' | 'light' | 'dark';
export type Scheme = 'light' | 'dark';

export const appearanceKey = 'grove-appearance';
export const appearances: readonly Appearance[] = ['system', 'light', 'dark'];
export const themeColors: Readonly<Record<Scheme, string>> = {
  dark: '#111111',
  light: '#fbfaf8',
};

const changed = 'grove-appearance-change';

function subscribe(onChange: () => void) {
  window.addEventListener('storage', onChange);
  window.addEventListener(changed, onChange);
  return () => {
    window.removeEventListener('storage', onChange);
    window.removeEventListener(changed, onChange);
  };
}

function read(): Appearance {
  try {
    const stored = localStorage.getItem(appearanceKey);
    return stored === 'light' || stored === 'dark' ? stored : 'system';
  } catch {
    return 'system';
  }
}

function write(next: Appearance) {
  try {
    if (next === 'system') {
      localStorage.removeItem(appearanceKey);
    } else {
      localStorage.setItem(appearanceKey, next);
    }
  } catch {
    return;
  }
}

function paint(scheme: Scheme) {
  document.documentElement.dataset.theme = scheme;
  document.querySelector('meta[name="theme-color"]')?.setAttribute('content', themeColors[scheme]);
}

export function useAppearance() {
  const appearance = useSyncExternalStore(subscribe, read, () => 'system' as const);
  const systemDark = useMediaQuery('(prefers-color-scheme: dark)');
  const scheme: Scheme = appearance === 'system' ? (systemDark ? 'dark' : 'light') : appearance;

  useEffect(() => {
    paint(scheme);
  }, [scheme]);

  const setAppearance = useCallback((next: Appearance) => {
    write(next);
    window.dispatchEvent(new Event(changed));
  }, []);

  return { appearance, scheme, setAppearance };
}
