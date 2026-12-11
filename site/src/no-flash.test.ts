import { runInThisContext } from 'node:vm';
import docs from '#/site/docs/index.html?raw';
import landing from '#/site/index.html?raw';
import { appearanceKey, themeColors } from '@/lib/appearance';
import { stubColorScheme } from '@/lib/media-stub';

const inline = (html: string) => /<script>([\s\S]*?)<\/script>/.exec(html)?.[1] ?? '';

function run(html: string) {
  runInThisContext(inline(html));
}

describe.each([
  ['landing', landing],
  ['docs', docs],
])('%s inline appearance script', (_, html) => {
  beforeEach(() => {
    localStorage.clear();
    delete document.documentElement.dataset.theme;
    document.head.innerHTML = '<meta name="theme-color" content="#111111">';
  });

  it('runs in <head> before the stylesheet-bearing module script', () => {
    const head = html.slice(0, html.indexOf('</head>'));
    expect(head).toContain('grove-appearance');
    expect(html.indexOf('<script>')).toBeLessThan(html.indexOf('type="module"'));
  });

  it.each([
    [true, 'dark', themeColors.dark],
    [false, 'light', themeColors.light],
  ])('follows the system when nothing is stored (dark=%s)', (dark, theme, color) => {
    stubColorScheme(dark);
    run(html);
    expect(document.documentElement.dataset.theme).toBe(theme);
    expect(document.querySelector('meta[name="theme-color"]')).toHaveAttribute('content', color);
  });

  it.each(['light', 'dark'])('applies a stored %s over the system', (stored) => {
    stubColorScheme(stored === 'light');
    localStorage.setItem(appearanceKey, stored);
    run(html);
    expect(document.documentElement.dataset.theme).toBe(stored);
  });

  it('falls back to the system when storage throws', () => {
    stubColorScheme(true);
    vi.stubGlobal('localStorage', {
      getItem: () => {
        throw new Error('blocked');
      },
    });
    run(html);
    expect(document.documentElement.dataset.theme).toBe('dark');
  });
});

describe('inline script', () => {
  it('is identical on both pages', () => {
    expect(inline(landing)).toBe(inline(docs));
  });
});
