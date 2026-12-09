import { parseTheme, themeList } from './themes';

const file = `# Muted lightens comment to pass 4.5:1.
source = "https://example.com/palette"

bg = "#282A36"
text = "#F8F8F2"
accent = "#BD93F9"
match = "#F1FA8C"
`;

describe('parseTheme', () => {
  it('reads the name from the path and the colors from the file', () => {
    expect(parseTheme('/themes/my-theme.toml', file)).toEqual({
      name: 'my-theme',
      source: 'https://example.com/palette',
      colors: { bg: '#282A36', text: '#F8F8F2', accent: '#BD93F9', match: '#F1FA8C' },
    });
  });

  it('leaves a missing color empty', () => {
    expect(parseTheme('/themes/bare.toml', 'source = "https://x.dev"\n').colors.bg).toBe('');
  });
});

describe('themeList', () => {
  it('puts branch first, then the theme files by name', () => {
    const names = themeList({
      '/themes/rose-pine.toml': file,
      '/themes/dracula.toml': file,
      '/themes/rose-pine-dawn.toml': file,
    }).map((t) => t.name);
    expect(names).toEqual(['branch', 'dracula', 'rose-pine', 'rose-pine-dawn']);
  });
});
