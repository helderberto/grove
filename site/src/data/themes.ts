export type ThemeVariant = 'dark' | 'light';

export const colorRoles = [
  'bg',
  'panel',
  'border',
  'selection',
  'text',
  'muted',
  'accent',
  'match',
  'live',
  'stale',
  'gone',
  'agentClaude',
  'agentCodex',
  'agentCopilot',
  'agentGemini',
  'agentGrok',
] as const;

export type ColorRole = (typeof colorRoles)[number];

export type ThemeColors = Record<ColorRole, string>;

export interface ThemeInfo {
  name: string;
  source: string;
  variant: ThemeVariant;
  colors: ThemeColors;
}

export const branch: ThemeInfo = {
  name: 'branch',
  source: 'https://github.com/helderberto/grove',
  variant: 'dark',
  colors: {
    bg: '#111111',
    panel: '#1A1A1A',
    border: '#2E2E2E',
    selection: '#2A1A14',
    text: '#EDEDED',
    muted: '#8A8A8A',
    accent: '#FF6A3D',
    match: '#FFD166',
    live: '#4CC38A',
    stale: '#F2A93B',
    gone: '#8A8A8A',
    agentClaude: '#D99A6C',
    agentCodex: '#7FA8D9',
    agentCopilot: '#6CC4C0',
    agentGemini: '#D98BB8',
    agentGrok: '#A99BD9',
  },
};

function value(body: string, key: string): string {
  return new RegExp(`^${key}\\s*=\\s*"([^"]*)"`, 'm').exec(body)?.[1] ?? '';
}

function colorsFrom(body: string): ThemeColors {
  return {
    bg: value(body, 'bg'),
    panel: value(body, 'panel'),
    border: value(body, 'border'),
    selection: value(body, 'selection'),
    text: value(body, 'text'),
    muted: value(body, 'muted'),
    accent: value(body, 'accent'),
    match: value(body, 'match'),
    live: value(body, 'live'),
    stale: value(body, 'stale'),
    gone: value(body, 'gone'),
    agentClaude: value(body, 'agent_claude'),
    agentCodex: value(body, 'agent_codex'),
    agentCopilot: value(body, 'agent_copilot'),
    agentGemini: value(body, 'agent_gemini'),
    agentGrok: value(body, 'agent_grok'),
  };
}

export function parseTheme(path: string, body: string): ThemeInfo {
  return {
    name: path.replace(/^.*\//, '').replace(/\.toml$/, ''),
    source: value(body, 'source'),
    variant: value(body, 'variant') === 'light' ? 'light' : 'dark',
    colors: colorsFrom(body),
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
