import { stubColorScheme } from './media-stub';

describe('stubColorScheme', () => {
  it('answers color scheme and width queries', () => {
    stubColorScheme(true, false);
    expect(matchMedia('(prefers-color-scheme: dark)').matches).toBe(true);
    expect(matchMedia('(min-width: 48rem)').matches).toBe(false);
  });

  it('notifies listeners when the scheme changes', () => {
    const media = stubColorScheme(false);
    const list = matchMedia('(prefers-color-scheme: dark)');
    const onChange = vi.fn();
    list.addEventListener('change', onChange);
    media.setDark(true);
    expect(onChange).toHaveBeenCalledOnce();
    expect(matchMedia('(prefers-color-scheme: dark)').matches).toBe(true);
  });
});
