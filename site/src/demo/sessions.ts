import type { DemoSession } from './filter'

export const demoSessions: readonly DemoSession[] = [
  { repo: 'shop', worktree: 'checkout', branch: 'checkout-v2', agent: 'claude', first: 'split the checkout form into steps', last: 'add the address autocomplete', age: '12m', favorite: true },
  { repo: 'api', worktree: 'auth', branch: 'oauth-scopes', agent: 'codex', first: 'add OAuth scopes to the token endpoint', last: 'rotate the signing keys', age: '2h' },
  { repo: 'api', worktree: '', branch: 'main', agent: 'claude', first: 'why is the rate limiter flaky in CI', last: 'pin the clock in the test', age: '1d' },
  { repo: 'dotfiles', worktree: '', branch: 'zsh', agent: 'gemini', first: 'tune the zsh prompt', last: 'bind ctrl+g to grove --inline', age: '3d' },
  { repo: 'shop', worktree: 'search', branch: 'search-facets', agent: 'copilot', first: 'add facets to product search', last: 'cache facet counts', age: '4d' },
  { repo: 'docs-site', worktree: '', branch: 'main', agent: 'grok', first: 'migrate the docs to plain HTML', last: 'fix the code blocks on mobile', age: '6d' },
]
