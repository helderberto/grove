import { searchIndex, suggestionIds } from './search-index';
import { DocsPage } from '@/docs/docs-page';
import { nav } from '@/docs/nav';
import { Landing } from '@/landing/landing';
import { render, screen } from '@/lib/testing-library';

const docsHash = (href: string) => href.replace('/docs/#', '');

describe('search index', () => {
  it('has unique ids', () => {
    const ids = searchIndex.map((e) => e.id);
    expect(new Set(ids).size).toBe(ids.length);
  });

  it('suggests entries that exist', () => {
    const ids = searchIndex.map((e) => e.id);
    expect(ids).toEqual(expect.arrayContaining([...suggestionIds]));
  });

  it('lists every docs nav section', () => {
    const ids = searchIndex.filter((e) => e.heading && e.page === 'docs').map((e) => e.id);
    for (const [id] of nav.flatMap((g) => g.items)) {
      expect(ids).toContain(`docs:${id}`);
    }
  });

  it('lists every heading id rendered on the docs page', () => {
    render(<DocsPage />);
    const indexed = new Set(
      searchIndex.filter((e) => e.page === 'docs').map((e) => docsHash(e.href)),
    );
    const missing = screen
      .getAllByRole('heading')
      .map((h) => h.id)
      .filter((id) => id && !indexed.has(id));
    expect(missing).toEqual([]);
  });

  it('points every docs entry at an element on the docs page', () => {
    render(<DocsPage />);
    const missing = searchIndex
      .filter((e) => e.page === 'docs' && !document.getElementById(docsHash(e.href)))
      .map((e) => e.href);
    expect(missing).toEqual([]);
  });

  it('points every landing entry at a section whose heading matches', () => {
    render(<Landing />);
    const headings = screen.getAllByRole('heading', { level: 2 });
    for (const entry of searchIndex.filter((e) => e.page === 'landing')) {
      const section = document.getElementById(entry.href.replace('/#', ''));
      expect(section).not.toBeNull();
      expect(headings.find((h) => section?.contains(h))).toHaveTextContent(entry.title);
    }
  });

  it('covers commands, flags, keys, filters, config, themes, MCP tools and prompts', () => {
    const titles = searchIndex.map((e) => e.title);
    expect(titles).toEqual(
      expect.arrayContaining([
        'grove mcp',
        '--here',
        'Ctrl-f',
        'repo:<text>',
        'group_by_repo',
        'catppuccin-latte',
        'search_sessions',
        'Propose AGENTS.md rules',
        'Claude Code',
      ]),
    );
  });

  it('documents every config key it indexes', () => {
    render(<DocsPage />);
    const keys = searchIndex.filter((e) => e.id.startsWith('docs:config:')).map((e) => e.title);
    expect(keys.length).toBeGreaterThan(4);
    for (const key of keys) {
      expect(screen.getAllByText(new RegExp(key)).length).toBeGreaterThan(0);
    }
  });
});
