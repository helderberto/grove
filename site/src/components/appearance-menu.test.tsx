import { AppearanceMenu } from './appearance-menu';
import { appearanceKey } from '@/lib/appearance';
import { stubColorScheme } from '@/lib/media-stub';
import { render, screen } from '@/lib/testing-library';

const trigger = (name: string) => screen.getByRole('button', { name });

describe('AppearanceMenu', () => {
  beforeEach(() => {
    localStorage.clear();
    stubColorScheme(true);
  });

  it('names the current choice on the icon button', () => {
    render(<AppearanceMenu />);
    expect(trigger('Appearance: System')).toHaveAttribute('aria-expanded', 'false');
  });

  it('lists System, Light and Dark with the current one checked', async () => {
    const { user } = render(<AppearanceMenu />);
    await user.click(trigger('Appearance: System'));
    expect(screen.getByRole('menu', { name: 'Appearance' })).toBeInTheDocument();
    const items = screen.getAllByRole('menuitemradio');
    expect(items.map((i) => i.textContent)).toEqual(['System', 'Light', 'Dark']);
    expect(screen.getByRole('menuitemradio', { name: 'System' })).toBeChecked();
    expect(screen.getByRole('menuitemradio', { name: 'Light' })).not.toBeChecked();
  });

  it('focuses the checked item and moves with arrow keys', async () => {
    const { user } = render(<AppearanceMenu />);
    await user.click(trigger('Appearance: System'));
    expect(screen.getByRole('menuitemradio', { name: 'System' })).toHaveFocus();
    await user.keyboard('{ArrowDown}');
    expect(screen.getByRole('menuitemradio', { name: 'Light' })).toHaveFocus();
    await user.keyboard('{End}');
    expect(screen.getByRole('menuitemradio', { name: 'Dark' })).toHaveFocus();
    await user.keyboard('{ArrowDown}');
    expect(screen.getByRole('menuitemradio', { name: 'System' })).toHaveFocus();
    await user.keyboard('{ArrowUp}{Home}');
    expect(screen.getByRole('menuitemradio', { name: 'System' })).toHaveFocus();
  });

  it('persists a pick, closes and returns focus to the button', async () => {
    const { user } = render(<AppearanceMenu />);
    await user.click(trigger('Appearance: System'));
    await user.click(screen.getByRole('menuitemradio', { name: 'Dark' }));
    expect(localStorage.getItem(appearanceKey)).toBe('dark');
    expect(screen.queryByRole('menu')).not.toBeInTheDocument();
    expect(trigger('Appearance: Dark')).toHaveFocus();
  });

  it('closes on Escape and returns focus', async () => {
    const { user } = render(<AppearanceMenu />);
    await user.click(trigger('Appearance: System'));
    await user.keyboard('{Escape}');
    expect(screen.queryByRole('menu')).not.toBeInTheDocument();
    expect(trigger('Appearance: System')).toHaveFocus();
  });

  it('closes on an outside click and on Tab', async () => {
    const { user } = render(
      <>
        <AppearanceMenu />
        <button type="button">elsewhere</button>
      </>,
    );
    await user.click(trigger('Appearance: System'));
    await user.click(screen.getByRole('button', { name: 'elsewhere' }));
    expect(screen.queryByRole('menu')).not.toBeInTheDocument();
    await user.click(trigger('Appearance: System'));
    await user.keyboard('{Tab}');
    expect(screen.queryByRole('menu')).not.toBeInTheDocument();
  });
});
