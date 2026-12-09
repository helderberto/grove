import { useEffect, type RefObject } from 'react';
import type { ThemeInfo } from '@/data/themes';
import { themeVars } from './theme-vars';

export function useThemeVars(ref: RefObject<HTMLElement | null>, theme: ThemeInfo) {
  useEffect(() => {
    const el = ref.current;
    if (!el) {
      return;
    }
    const vars = Object.entries(themeVars(theme.colors));
    for (const [name, value] of vars) {
      if (theme.name === 'branch') {
        el.style.removeProperty(name);
      } else {
        el.style.setProperty(name, value);
      }
    }
  }, [ref, theme]);
}
