import { colorRoles, parseTheme, themeList, themes } from './themes';

const file = `# Muted lightens comment to pass 4.5:1.
source = "https://example.com/palette"
variant = "light"

bg = "#282A36"
panel = "#2B2E3B"
border = "#44475A"
selection = "#383B4D"
text = "#F8F8F2"
muted = "#A4A9C2"
accent = "#BD93F9"
match = "#F1FA8C"
live = "#50FA7B"
stale = "#FFB86C"
gone = "#A4A9C2"
agent_claude = "#FFB86C"
agent_codex = "#8BE9FD"
agent_copilot = "#69E0C8"
agent_gemini = "#FF79C6"
agent_grok = "#CBB5FA"
`;

describe('parseTheme', () => {
  it('reads the name, source, variant and every color role from the file', () => {
    expect(parseTheme('/themes/my-theme.toml', file)).toEqual({
      name: 'my-theme',
      source: 'https://example.com/palette',
      variant: 'light',
      colors: {
        bg: '#282A36',
        panel: '#2B2E3B',
        border: '#44475A',
        selection: '#383B4D',
        text: '#F8F8F2',
        muted: '#A4A9C2',
        accent: '#BD93F9',
        match: '#F1FA8C',
        live: '#50FA7B',
        stale: '#FFB86C',
        gone: '#A4A9C2',
        agentClaude: '#FFB86C',
        agentCodex: '#8BE9FD',
        agentCopilot: '#69E0C8',
        agentGemini: '#FF79C6',
        agentGrok: '#CBB5FA',
      },
    });
  });

  it('leaves a missing color empty and a missing variant dark', () => {
    const bare = parseTheme('/themes/bare.toml', 'source = "https://x.dev"\n');
    expect(bare.colors.bg).toBe('');
    expect(bare.variant).toBe('dark');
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

describe('built-in themes', () => {
  it('has every color role as a hex value in every theme', () => {
    for (const theme of themes) {
      for (const role of colorRoles) {
        expect(theme.colors[role], `${theme.name} ${role}`).toMatch(/^#[0-9A-Fa-f]{6}$/);
      }
    }
  });

  it('has both dark and light themes', () => {
    expect(new Set(themes.map((t) => t.variant))).toEqual(new Set(['dark', 'light']));
  });
});
