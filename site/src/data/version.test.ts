import { latestVersion } from './version';

describe('latestVersion', () => {
  it.each([
    ['## [Unreleased]\n\n## [0.3.0] - 2026-12-10\n\n## [0.2.0] - 2026-12-09\n', '0.3.0'],
    ['# Changelog\n\n## [1.0.0] - 2027-01-01\n', '1.0.0'],
    ['# Changelog\n\n## [Unreleased]\n', 'dev'],
  ])('reads the newest release', (changelog, want) => {
    expect(latestVersion(changelog)).toBe(want);
  });
});
