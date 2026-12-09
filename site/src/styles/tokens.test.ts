import { readFileSync } from 'node:fs';
import { resolve } from 'node:path';
import { themeColors } from '@/lib/appearance';

const css = readFileSync(resolve(import.meta.dirname, 'global.css'), 'utf8');

function block(selector: string): Record<string, string> {
  const body = new RegExp(`${selector}\\s*\\{([^}]*)\\}`).exec(css)?.[1] ?? '';
  return Object.fromEntries(
    [...body.matchAll(/(--[\w-]+):\s*(#[0-9a-fA-F]{6});/g)].map((m) => [m[1] ?? '', m[2] ?? '']),
  );
}

const dark = block(String.raw`:root,\s*\[data-theme='dark'\]`);
const light = block(String.raw`:root\[data-theme='light'\],\s*\[data-theme='light'\]`);

function luminance(hex: string): number {
  const [r = 0, g = 0, b = 0] = [1, 3, 5]
    .map((i) => parseInt(hex.slice(i, i + 2), 16) / 255)
    .map((v) => (v <= 0.03928 ? v / 12.92 : ((v + 0.055) / 1.055) ** 2.4));
  return 0.2126 * r + 0.7152 * g + 0.0722 * b;
}

function contrast(a: string, b: string): number {
  const [hi = 0, lo = 0] = [luminance(a), luminance(b)].toSorted((x, y) => y - x);
  return (hi + 0.05) / (lo + 0.05);
}

const surfaces = ['--bg', '--bg-raised', '--panel', '--code-bg', '--selection'];
const texts = [
  '--text',
  '--text-soft',
  '--muted',
  '--accent',
  '--match',
  '--live',
  '--agent-claude',
  '--agent-codex',
  '--agent-gemini',
  '--agent-copilot',
  '--agent-grok',
];

describe('color tokens', () => {
  it('defines the same tokens for light and dark', () => {
    expect(Object.keys(light).toSorted()).toEqual(Object.keys(dark).toSorted());
    expect(Object.keys(light).length).toBeGreaterThan(15);
  });

  it('keeps the theme-color meta in step with --bg', () => {
    expect(themeColors.dark.toLowerCase()).toBe(dark['--bg']);
    expect(themeColors.light.toLowerCase()).toBe(light['--bg']);
  });

  describe.each([
    ['light', light],
    ['dark', dark],
  ])('%s palette', (_, tokens) => {
    it.each(texts.flatMap((t) => surfaces.map((s) => [t, s])))(
      '%s on %s is at least 4.5:1',
      (text, surface) => {
        const ratio = contrast(tokens[text ?? ''] ?? '', tokens[surface ?? ''] ?? '');
        expect(ratio).toBeGreaterThanOrEqual(4.5);
      },
    );
  });
});
