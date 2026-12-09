export interface NavGroup {
  title: string;
  items: readonly (readonly [id: string, title: string])[];
}

export const nav: readonly NavGroup[] = [
  {
    title: 'Start',
    items: [
      ['install', 'Install'],
      ['quick-start', 'Quick start'],
      ['local-first', 'Local-first'],
    ],
  },
  {
    title: 'Reference',
    items: [
      ['commands', 'Commands'],
      ['flags', 'Flags'],
      ['picker-keys', 'Picker keys'],
      ['vim', 'Vim keymap'],
      ['filtering', 'Filtering'],
      ['favorites', 'Favorites'],
      ['grouping', 'Grouping by repo'],
      ['settings', 'Settings popup'],
      ['dashboard', 'Dashboard'],
      ['inline', 'Inline mode'],
      ['mcp', 'Use from your AI app'],
      ['learn', 'Learn from your sessions'],
    ],
  },
  {
    title: 'Customize',
    items: [
      ['config', 'Configuration'],
      ['themes', 'Themes'],
      ['custom-themes', 'Custom themes'],
      ['add-a-theme', 'Add a theme'],
    ],
  },
  {
    title: 'Internals',
    items: [
      ['agents', 'Agents'],
      ['how-it-works', 'How it works'],
      ['scripting', 'Scripting with grove ls'],
      ['exit-codes', 'Exit codes'],
      ['for-agents', 'For coding agents'],
    ],
  },
];
