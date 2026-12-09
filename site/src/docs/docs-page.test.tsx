import { DocsPage } from './docs-page';
import { render, screen, within } from '@/lib/testing-library';

const cliSurface = [
  'grove dash',
  'grove ls',
  'grove themes',
  'grove config path',
  'grove config init',
  'grove --version',
  '--here',
  '--all',
  '--theme NAME',
  '--icons',
  '--inline',
  '--height N',
  'repo:<text>',
  'agent:<text>',
  'branch:<text>',
  'GROVE_ICONS=1',
  'XDG_CONFIG_HOME',
  'brew update && brew upgrade grove',
  'group_by_repo = true',
];

describe('DocsPage', () => {
  beforeEach(() => {
    vi.stubGlobal('matchMedia', () => ({
      matches: true,
      addEventListener: () => {},
      removeEventListener: () => {},
    }));
  });

  it.each(cliSurface)('documents %s', (item) => {
    render(<DocsPage />);
    expect(screen.getAllByText(item).length).toBeGreaterThan(0);
  });

  it('points every nav link at a section heading', () => {
    render(<DocsPage />);
    const nav = screen.getByRole('navigation', { name: 'Documentation' });
    const targets = within(nav)
      .getAllByRole('link')
      .map((a) => a.getAttribute('href'));
    const anchors = screen.getAllByRole('heading').map((h) => `#${h.id}`);
    expect(targets.length).toBeGreaterThan(10);
    expect(anchors).toEqual(expect.arrayContaining(targets));
  });

  it('marks the section in the URL hash as current', () => {
    vi.stubGlobal('location', new URL('http://localhost/docs/#flags'));
    render(<DocsPage />);
    expect(screen.getByRole('link', { name: 'Flags' })).toHaveAttribute('aria-current', 'location');
  });
});
