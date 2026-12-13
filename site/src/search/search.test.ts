import { search, tokenize } from './search';
import { searchIndex, suggestionIds } from './search-index';

const titles = (q: string) => search(q).map((e) => e.title);

describe('tokenize', () => {
  it('lowercases and splits on whitespace', () => {
    expect(tokenize('  Group  BY ')).toEqual(['group', 'by']);
  });
});

describe('search', () => {
  it('suggests the main sections for an empty query', () => {
    expect(search('  ').map((e) => e.id)).toEqual(suggestionIds);
  });

  it('puts an exact title first', () => {
    expect(titles('flags')[0]).toBe('Flags');
  });

  it('ranks title prefixes above description matches', () => {
    const results = titles('--he');
    expect(results.slice(0, 3)).toEqual(['--here', '--height N', '--help']);
  });

  it('finds rows by their description', () => {
    expect(titles('worktree remove')).toContain('d');
  });

  it('finds the dashboard diff key', () => {
    expect(titles('worktree diff')).toContain('v');
  });

  it('requires every word to match', () => {
    expect(titles('zzzz flags')).toEqual([]);
  });

  it.each([
    ['ctrl-f', 'Ctrl-f'],
    ['catppuccin', 'catppuccin-latte'],
    ['group_by_repo', 'group_by_repo'],
    ['search_sessions', 'search_sessions'],
    ['hotspots', 'hotspots'],
    ['agent:', 'agent:<text>'],
    ['exit', 'Exit codes'],
    ['claude', 'Claude Code'],
  ])('finds "%s" -> %s', (query, title) => {
    expect(titles(query)).toContain(title);
  });

  it('matches landing sections', () => {
    expect(search('trunk')[0]?.page).toBe('landing');
  });

  it('caps the number of results', () => {
    expect(search('e').length).toBeLessThanOrEqual(20);
  });

  it('only returns entries from the index', () => {
    expect(search('grove').every((e) => searchIndex.includes(e))).toBe(true);
  });
});
