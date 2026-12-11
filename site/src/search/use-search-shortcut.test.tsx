import { useSearchShortcut } from './use-search-shortcut';
import { render } from '@/lib/testing-library';

interface ProbeProps {
  onOpen: () => void;
}

function Probe({ onOpen }: Readonly<ProbeProps>) {
  useSearchShortcut(onOpen);
  return (
    <>
      <input aria-label="field" />
      <textarea aria-label="notes" />
      <button type="button">plain</button>
    </>
  );
}

describe('useSearchShortcut', () => {
  it.each(['{Control>}k{/Control}', '{Meta>}k{/Meta}', '{Control>}K{/Control}'])(
    'opens on %s from anywhere, even in a field',
    async (keys) => {
      const onOpen = vi.fn();
      const { user } = render(<Probe onOpen={onOpen} />);
      await user.click(document.querySelector('input') ?? document.body);
      await user.keyboard(keys);
      expect(onOpen).toHaveBeenCalledOnce();
    },
  );

  it('opens on / when focus is not in a text field', async () => {
    const onOpen = vi.fn();
    const { user } = render(<Probe onOpen={onOpen} />);
    await user.keyboard('/');
    expect(onOpen).toHaveBeenCalledOnce();
  });

  it('does not open on / while typing in a field or textarea', async () => {
    const onOpen = vi.fn();
    const { user } = render(<Probe onOpen={onOpen} />);
    await user.click(document.querySelector('input') ?? document.body);
    await user.keyboard('/');
    await user.click(document.querySelector('textarea') ?? document.body);
    await user.keyboard('/');
    expect(onOpen).not.toHaveBeenCalled();
  });

  it('ignores a plain k and other chords', async () => {
    const onOpen = vi.fn();
    const { user } = render(<Probe onOpen={onOpen} />);
    await user.keyboard('k{Control>}j{/Control}{Control>}/{/Control}');
    expect(onOpen).not.toHaveBeenCalled();
  });

  it('stops listening on unmount', async () => {
    const onOpen = vi.fn();
    const { user, unmount } = render(<Probe onOpen={onOpen} />);
    unmount();
    await user.keyboard('/');
    expect(onOpen).not.toHaveBeenCalled();
  });
});
