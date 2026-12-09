import { isApplePlatform, shortcutLabel } from './platform';

describe('shortcutLabel', () => {
  it.each([
    ['userAgentData mac', { userAgentData: { platform: 'macOS' } }, '⌘K'],
    ['navigator.platform mac', { platform: 'MacIntel' }, '⌘K'],
    ['iPhone', { platform: 'iPhone' }, '⌘K'],
    ['iPad userAgent', { platform: '', userAgent: 'Mozilla/5.0 (iPad; CPU OS 17)' }, '⌘K'],
    ['windows', { userAgentData: { platform: 'Windows' } }, 'Ctrl K'],
    ['linux', { platform: 'Linux x86_64' }, 'Ctrl K'],
    ['unknown', {}, 'Ctrl K'],
  ])('%s', (_, nav, label) => {
    expect(shortcutLabel(nav)).toBe(label);
  });

  it('reads the real navigator by default', () => {
    vi.stubGlobal('navigator', { platform: 'MacIntel' });
    expect(isApplePlatform()).toBe(true);
  });
});
