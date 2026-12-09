import { ThemeSelect } from './theme-select';
import { themes } from '@/data/themes';
import { render, screen, within } from '@/lib/testing-library';

describe('ThemeSelect', () => {
  it('is a labelled select showing the current theme', () => {
    render(<ThemeSelect themes={themes} value="branch" onChange={() => {}} />);
    expect(screen.getByRole('combobox', { name: 'Theme' })).toHaveValue('branch');
  });

  it('lists every theme under a Dark and a Light group', () => {
    render(<ThemeSelect themes={themes} value="branch" onChange={() => {}} />);
    const dark = within(screen.getByRole('group', { name: 'Dark' })).getAllByRole('option');
    const light = within(screen.getByRole('group', { name: 'Light' })).getAllByRole('option');
    expect(dark.length + light.length).toBe(themes.length);
    expect(dark.map((o) => o.textContent)).toContain('branch');
    expect(light.map((o) => o.textContent)).toContain('solarized-light');
  });

  it('reports the chosen theme name', async () => {
    const onChange = vi.fn();
    const { user } = render(<ThemeSelect themes={themes} value="branch" onChange={onChange} />);
    await user.selectOptions(screen.getByRole('combobox', { name: 'Theme' }), 'nord');
    expect(onChange).toHaveBeenCalledWith('nord');
  });
});
