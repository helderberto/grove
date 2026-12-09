import { renderToString } from 'react-dom/server';
import { DocsNav } from './docs-nav';
import { render, screen } from '@/lib/testing-library';

const viewport = (wide: boolean) =>
  vi.stubGlobal('matchMedia', (query: string) => ({
    matches: wide,
    media: query,
    addEventListener: () => {},
    removeEventListener: () => {},
  }));

describe('DocsNav', () => {
  it('shows every section on a wide screen', () => {
    viewport(true);
    render(<DocsNav />);
    expect(screen.getByRole('link', { name: 'Flags' })).toBeVisible();
  });

  it('folds the sections behind a summary on a narrow screen', async () => {
    viewport(false);
    const { user } = render(<DocsNav />);
    expect(screen.getByRole('link', { name: 'Flags' })).not.toBeVisible();
    await user.click(screen.getByText('On this page'));
    expect(screen.getByRole('link', { name: 'Flags' })).toBeVisible();
  });

  it('prerenders folded, so a phone keeps its layout after hydration', () => {
    expect(renderToString(<DocsNav />)).not.toMatch(/<details[^>]*\bopen\b/);
  });
});
