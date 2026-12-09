import { useScrollLock } from './use-scroll-lock';
import { render } from '@/lib/testing-library';

function Probe({ locked }: Readonly<{ locked: boolean }>) {
  useScrollLock(locked);
  return null;
}

describe('useScrollLock', () => {
  it('locks body scroll while active and restores it after', () => {
    document.body.style.overflow = 'auto';
    const { rerender, unmount } = render(<Probe locked />);
    expect(document.body.style.overflow).toBe('hidden');
    rerender(<Probe locked={false} />);
    expect(document.body.style.overflow).toBe('auto');
    rerender(<Probe locked />);
    unmount();
    expect(document.body.style.overflow).toBe('auto');
  });
});
