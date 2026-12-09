import { filterSessions, type DemoSession } from './filter';

const s = (over: Partial<DemoSession>): DemoSession => ({
  repo: 'r',
  worktree: '',
  branch: 'main',
  agent: 'claude',
  first: '',
  last: '',
  age: '1d',
  ...over,
});

const list = [
  s({ repo: 'shop', worktree: 'checkout', first: 'split the checkout form' }),
  s({
    repo: 'api',
    agent: 'codex',
    branch: 'oauth-scopes',
    first: 'add OAuth scopes',
    last: 'rotate the signing keys',
  }),
  s({ repo: 'api', first: 'flaky rate limiter' }),
];

describe('filterSessions', () => {
  it.each([
    ['', [0, 1, 2]],
    ['repo:api', [1, 2]],
    ['REPO:API', [1, 2]],
    ['agent:codex', [1]],
    ['branch:oauth', [1]],
    ['repo:api flaky', [2]],
    ['rotate', [1]],
    ['checkout', [0]],
    ['repo:', [0, 1, 2]],
    ['foo:bar', []],
  ])('%s', (query, want) => {
    expect(filterSessions(list, query).map((m) => list.indexOf(m.session))).toEqual(want);
  });

  it('splits the first prompt around the match', () => {
    expect(filterSessions(list, 'checkout form')[0]?.match).toEqual({
      pre: 'split the ',
      hit: 'checkout form',
      post: '',
    });
  });

  it('leaves the prompt whole when the match is elsewhere', () => {
    expect(filterSessions(list, 'rotate')[0]?.match).toEqual({
      pre: 'add OAuth scopes',
      hit: '',
      post: '',
    });
  });
});
