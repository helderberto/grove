import { ThemeGallery } from './theme-gallery';
import { render, screen } from '@/lib/testing-library';

const nord = {
  name: 'nord',
  source: 'https://www.nordtheme.com',
  colors: { bg: '#2E3440', text: '#D8DEE9', accent: '#88C0D0', match: '#EBCB8B' },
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
});
