import { themeVars } from './theme-vars';
import { colorRoles, parseTheme } from '@/data/themes';

describe('themeVars', () => {
  it('maps every color role to one custom property', () => {
    const { colors } = parseTheme('/themes/x.toml', 'bg = "#111111"\nagent_grok = "#A99BD9"\n');
    const vars = themeVars(colors);
    expect(Object.keys(vars)).toHaveLength(colorRoles.length);
    expect(vars['--bg-raised']).toBe('#111111');
    expect(vars['--agent-grok']).toBe('#A99BD9');
    expect(Object.keys(vars).every((name) => name.startsWith('--'))).toBe(true);
  });
});
