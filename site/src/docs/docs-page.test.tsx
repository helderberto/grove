import { DocsPage } from './docs-page';
import { render, screen, within } from '@/lib/testing-library';

const cliSurface = [
  'grove dash',
  'grove ls',
  'grove mcp',
  'grove themes',
  'grove themes NAME',
  'grove settings',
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
  'file:<text>',
  'GROVE_ICONS=1',
  'XDG_CONFIG_HOME',
  '$XDG_STATE_HOME/sandwright/runs/*.json',
  'brew update && brew upgrade grove',
  'group_by_repo = true',
  'theme = "auto"',
  'theme_dark',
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

  it('links every theme to its upstream palette', () => {
    render(<DocsPage />);
    expect(screen.getByRole('link', { name: 'dracula' })).toHaveAttribute(
      'href',
      'https://spec.draculatheme.com',
    );
    expect(screen.getByRole('link', { name: 'branch' })).toBeInTheDocument();
  });

  it('explains how to add a theme', () => {
    render(<DocsPage />);
    expect(screen.getByRole('heading', { name: 'Add a theme' })).toBeInTheDocument();
    expect(screen.getAllByText('themes/<name>.toml').length).toBeGreaterThan(0);
  });

  it('marks the section in the URL hash as current', () => {
    vi.stubGlobal('location', new URL('http://localhost/docs/#flags'));
    render(<DocsPage />);
    expect(screen.getByRole('link', { name: 'Flags' })).toHaveAttribute('aria-current', 'location');
  });

  it('documents local-first in the nav and body', () => {
    render(<DocsPage />);
    expect(screen.getByRole('link', { name: 'Local-first' })).toHaveAttribute(
      'href',
      '#local-first',
    );
    expect(screen.getByRole('heading', { name: 'Local-first' })).toBeInTheDocument();
  });
});
