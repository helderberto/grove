import landingTemplate from '#/site/index.html?raw';
import { pageHtml } from './prerender';

describe('pageHtml', () => {
  it.each([
    ['landing', /<h1[^>]*>/],
    ['docs', /<h1[^>]*>/],
  ] as const)('puts the %s page into #root', (page, heading) => {
    const html = pageHtml({ template: landingTemplate, page });
    expect(html).toMatch(heading);
    expect(html).not.toContain('<div id="root"></div>');
  });

  it('fails loudly when the template has no empty #root', () => {
    expect(() => pageHtml({ template: '<html></html>', page: 'landing' })).toThrow('#root');
  });
});
