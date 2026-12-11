import { useRef } from 'react';
import { useDismiss } from './use-dismiss';
import { render, screen } from '@/lib/testing-library';

interface ProbeProps {
  onDismiss: () => void;
  active?: boolean;
}

function Probe({ onDismiss, active = true }: Readonly<ProbeProps>) {
  const ref = useRef<HTMLDivElement>(null);
  useDismiss({ ref, active, onDismiss });
  return (
    <>
      <div ref={ref}>
        <button type="button">inside</button>
      </div>
      <button type="button">outside</button>
    </>
  );
}

describe('useDismiss', () => {
  it('dismisses on Escape', async () => {
    const onDismiss = vi.fn();
    const { user } = render(<Probe onDismiss={onDismiss} />);
    await user.keyboard('{Escape}');
    expect(onDismiss).toHaveBeenCalledOnce();
  });

  it('dismisses on an outside pointer, not an inside one', async () => {
    const onDismiss = vi.fn();
    const { user } = render(<Probe onDismiss={onDismiss} />);
    await user.click(screen.getByRole('button', { name: 'inside' }));
    expect(onDismiss).not.toHaveBeenCalled();
    await user.click(screen.getByRole('button', { name: 'outside' }));
    expect(onDismiss).toHaveBeenCalledOnce();
  });

  it('does nothing while inactive', async () => {
    const onDismiss = vi.fn();
    const { user } = render(<Probe onDismiss={onDismiss} active={false} />);
    await user.keyboard('{Escape}');
    expect(onDismiss).not.toHaveBeenCalled();
  });
});
