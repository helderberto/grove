import { MobileMenu } from './mobile-menu';
import { stubColorScheme } from '@/lib/media-stub';
import { render, screen } from '@/lib/testing-library';

const setup = (open: boolean) => {
  stubColorScheme(true, false);
  const props = { onToggle: vi.fn(), onClose: vi.fn() };
  const view = render(<MobileMenu open={open} docs={false} buttonRef={null} {...props} />);
  return { ...view, ...props };
};

describe('MobileMenu', () => {
  it('shows a collapsed menu button when closed', () => {
    setup(false);
    expect(screen.getByRole('button', { name: 'Menu' })).toHaveAttribute('aria-expanded', 'false');
    expect(screen.queryByRole('navigation')).not.toBeInTheDocument();
  });

  it('toggles from the button', async () => {
    const { user, onToggle } = setup(false);
    await user.click(screen.getByRole('button', { name: 'Menu' }));
    expect(onToggle).toHaveBeenCalledOnce();
  });

  it('lists links, Appearance and GitHub when open', () => {
    setup(true);
    expect(screen.getByRole('navigation', { name: 'Main' })).toBeInTheDocument();
    expect(screen.getByRole('radiogroup', { name: 'Appearance' })).toBeInTheDocument();
    expect(screen.getByRole('link', { name: 'grove on GitHub' })).toBeInTheDocument();
  });

  it('closes from the backdrop and when a link is followed', async () => {
    const { user, onClose } = setup(true);
    await user.click(screen.getByRole('button', { name: 'Close menu' }));
    await user.click(screen.getByRole('link', { name: 'Agents' }));
    expect(onClose).toHaveBeenCalledTimes(2);
  });
});
