export interface ThemeColors {
  bg: string;
  text: string;
  accent: string;
  match: string;
}

export interface ThemeInfo {
  name: string;
  source: string;
  colors: ThemeColors;
}

const branch: ThemeInfo = {
  name: 'branch',
  source: 'https://github.com/helderberto/grove',
  colors: { bg: '#111111', text: '#EDEDED', accent: '#FF6A3D', match: '#FFD166' },
};

function value(body: string, key: string): string {
  return new RegExp(`^${key}\\s*=\\s*"([^"]*)"`, 'm').exec(body)?.[1] ?? '';
}

export function parseTheme(path: string, body: string): ThemeInfo {
  return {
    name: path.replace(/^.*\//, '').replace(/\.toml$/, ''),
    source: value(body, 'source'),
    colors: {
      bg: value(body, 'bg'),
      text: value(body, 'text'),
      accent: value(body, 'accent'),
      match: value(body, 'match'),
    },
  };
}

export function themeList(files: Readonly<Record<string, string>>): ThemeInfo[] {
  const parsed = Object.entries(files)
    .map(([path, body]) => parseTheme(path, body))
    .toSorted((a, b) => a.name.localeCompare(b.name));
  return [branch, ...parsed];
}

export const themes = themeList(
  import.meta.glob<string>('#/themes/*.toml', { query: '?raw', import: 'default', eager: true }),
);
