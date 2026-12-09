import { AppearanceSegmented } from './appearance-segmented';
import { appearanceKey } from '@/lib/appearance';
import { stubColorScheme } from '@/lib/media-stub';
import { render, screen } from '@/lib/testing-library';

describe('AppearanceSegmented', () => {
  beforeEach(() => {
    localStorage.clear();
    stubColorScheme(false);
  });

  it('is a radiogroup labelled Appearance with three options', () => {
    render(<AppearanceSegmented />);
    const group = screen.getByRole('radiogroup', { name: 'Appearance' });
    expect(group).toBeInTheDocument();
    expect(screen.getAllByRole('radio').map((r) => r.parentElement?.textContent)).toEqual([
      'System',
      'Light',
      'Dark',
    ]);
    expect(screen.getByRole('radio', { name: 'System' })).toBeChecked();
  });

  it('stores Light and Dark, and System clears the key', async () => {
    const { user } = render(<AppearanceSegmented />);
    await user.click(screen.getByRole('radio', { name: 'Dark' }));
    expect(localStorage.getItem(appearanceKey)).toBe('dark');
    expect(screen.getByRole('radio', { name: 'Dark' })).toBeChecked();
    await user.click(screen.getByRole('radio', { name: 'System' }));
    expect(localStorage.getItem(appearanceKey)).toBeNull();
  });
});
