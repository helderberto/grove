import robots from '#/site/public/robots.txt?raw';

describe('robots.txt', () => {
  it('lets every crawler in', () => {
    expect(robots).toMatch(/^User-agent: \*$/m);
    expect(robots).toMatch(/^Allow: \/$/m);
  });
});
