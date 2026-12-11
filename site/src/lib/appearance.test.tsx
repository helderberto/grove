import { appearanceKey, themeColors, useAppearance } from './appearance';
import { stubColorScheme } from './media-stub';
import { render, screen, waitFor } from '@/lib/testing-library';

function Probe() {
  const { appearance, scheme, setAppearance } = useAppearance();
  return (
    <>
      <p>
        {appearance}/{scheme}
      </p>
      <button type="button" onClick={() => setAppearance('light')}>
        light
      </button>
      <button type="button" onClick={() => setAppearance('dark')}>
        dark
      </button>
      <button type="button" onClick={() => setAppearance('system')}>
        system
      </button>
    </>
  );
}

const html = () => document.documentElement;

describe('useAppearance', () => {
  beforeEach(() => {
    localStorage.clear();
    delete html().dataset.theme;
    document.head.insertAdjacentHTML('beforeend', '<meta name="theme-color" content="#000000">');
  });
  afterEach(() => {
    document.querySelector('meta[name="theme-color"]')?.remove();
  });

  it.each([
    [true, 'system/dark'],
    [false, 'system/light'],
  ])('follows the system when nothing is stored (dark=%s)', (dark, text) => {
    stubColorScheme(dark);
    render(<Probe />);
    expect(screen.getByText(text)).toBeInTheDocument();
  });

  it('starts from the stored choice over the system', () => {
    stubColorScheme(true);
    localStorage.setItem(appearanceKey, 'light');
    render(<Probe />);
    expect(screen.getByText('light/light')).toBeInTheDocument();
    expect(html().dataset.theme).toBe('light');
  });

  it('ignores junk in storage', () => {
    stubColorScheme(false);
    localStorage.setItem(appearanceKey, 'purple');
    render(<Probe />);
    expect(screen.getByText('system/light')).toBeInTheDocument();
  });

  it('switches, persists and paints the page and theme-color', async () => {
    stubColorScheme(true);
    const { user } = render(<Probe />);
    await user.click(screen.getByRole('button', { name: 'light' }));
    expect(localStorage.getItem(appearanceKey)).toBe('light');
    expect(html().dataset.theme).toBe('light');
    expect(document.querySelector('meta[name="theme-color"]')).toHaveAttribute(
      'content',
      themeColors.light,
    );
    await user.click(screen.getByRole('button', { name: 'dark' }));
    expect(html().dataset.theme).toBe('dark');
    expect(document.querySelector('meta[name="theme-color"]')).toHaveAttribute(
      'content',
      themeColors.dark,
    );
  });

  it('clears storage when System is chosen', async () => {
    stubColorScheme(false);
    localStorage.setItem(appearanceKey, 'dark');
    const { user } = render(<Probe />);
    await user.click(screen.getByRole('button', { name: 'system' }));
    expect(localStorage.getItem(appearanceKey)).toBeNull();
    expect(screen.getByText('system/light')).toBeInTheDocument();
  });

  it('follows a live system change only while on System', async () => {
    const media = stubColorScheme(false);
    const { user } = render(<Probe />);
    await waitFor(() => expect(html().dataset.theme).toBe('light'));
    media.setDark(true);
    await waitFor(() => expect(html().dataset.theme).toBe('dark'));
    await user.click(screen.getByRole('button', { name: 'light' }));
    media.setDark(false);
    media.setDark(true);
    expect(html().dataset.theme).toBe('light');
  });

  it('survives storage that throws', async () => {
    stubColorScheme(true);
    vi.stubGlobal('localStorage', {
      getItem: () => {
        throw new Error('blocked');
      },
      setItem: () => {
        throw new Error('blocked');
      },
      removeItem: () => {},
    });
    const { user } = render(<Probe />);
    await user.click(screen.getByRole('button', { name: 'light' }));
    expect(screen.getByText('system/dark')).toBeInTheDocument();
  });
});
