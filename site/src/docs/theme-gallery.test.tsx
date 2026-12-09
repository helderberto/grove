import { ThemeGallery } from './theme-gallery';
import { parseTheme, type ThemeInfo } from '@/data/themes';
import { render, screen, within } from '@/lib/testing-library';

const { colors } = parseTheme('/themes/blank.toml', '');

const nord: ThemeInfo = {
  name: 'nord',
  source: 'https://www.nordtheme.com',
  variant: 'dark',
  colors: { ...colors, bg: '#2E3440', text: '#D8DEE9', accent: '#88C0D0', match: '#EBCB8B' },
};
const dawn: ThemeInfo = {
  name: 'rose-pine-dawn',
  source: 'https://rosepinetheme.com',
  variant: 'light',
  colors,
};

describe('ThemeGallery', () => {
  it('lists each theme as a link to its palette', () => {
    render(<ThemeGallery themes={[nord]} />);
    expect(screen.getByRole('link', { name: 'nord' })).toHaveAttribute(
      'href',
      'https://www.nordtheme.com',
    );
  });

  it('hides the color sample from screen readers', () => {
    render(<ThemeGallery themes={[nord]} />);
    expect(screen.getAllByRole('listitem')).toHaveLength(1);
    expect(screen.queryByRole('img')).not.toBeInTheDocument();
  });

  it('groups themes under a Dark and a Light heading', () => {
    render(<ThemeGallery themes={[dawn, nord]} />);
    expect(screen.getByRole('heading', { name: 'Dark' })).toBeInTheDocument();
    expect(screen.getByRole('heading', { name: 'Light' })).toBeInTheDocument();
    const dark = within(screen.getByRole('list', { name: 'Dark themes' }));
    const light = within(screen.getByRole('list', { name: 'Light themes' }));
    expect(dark.getAllByRole('link').map((a) => a.textContent)).toEqual(['nord']);
    expect(light.getAllByRole('link').map((a) => a.textContent)).toEqual(['rose-pine-dawn']);
  });

  it('skips a group with no themes', () => {
    render(<ThemeGallery themes={[nord]} />);
    expect(screen.queryByRole('heading', { name: 'Light' })).not.toBeInTheDocument();
  });
});
