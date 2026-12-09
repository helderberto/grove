import { SearchButton } from './search-button';
import { render, screen } from '@/lib/testing-library';

describe('SearchButton', () => {
  it('opens on click and advertises the shortcut', async () => {
    const onClick = vi.fn();
    const { user } = render(<SearchButton onClick={onClick} />);
    const button = screen.getByRole('button', { name: /^Search/ });
    expect(button).toHaveAttribute('aria-keyshortcuts', 'Control+K Meta+K');
    await user.click(button);
    expect(onClick).toHaveBeenCalledOnce();
  });

  it.each([
    [{ userAgentData: { platform: 'macOS' } }, '⌘K'],
    [{ platform: 'iPad' }, '⌘K'],
    [{ platform: 'Win32' }, 'Ctrl K'],
    [{ platform: 'Linux x86_64' }, 'Ctrl K'],
  ])('shows the platform shortcut for %j', (nav, label) => {
    vi.stubGlobal('navigator', nav);
    render(<SearchButton onClick={() => {}} />);
    expect(screen.getByText(label)).toBeInTheDocument();
    expect(screen.getByRole('button', { name: `Search ${label}` })).toBeInTheDocument();
  });
});
