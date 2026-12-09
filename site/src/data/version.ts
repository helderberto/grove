import changelog from '#/CHANGELOG.md?raw';

export function latestVersion(text: string): string {
  return /^## \[(\d+\.\d+\.\d+)\]/m.exec(text)?.[1] ?? 'dev';
}

export const version = latestVersion(changelog);
