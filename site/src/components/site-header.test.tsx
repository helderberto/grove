import { SiteHeader } from './site-header';
import { stubColorScheme } from '@/lib/media-stub';
import { render, screen, within } from '@/lib/testing-library';

const menuButton = () => screen.getByRole('button', { name: 'Menu' });

describe('SiteHeader on desktop', () => {
  beforeEach(() => {
    localStorage.clear();
    stubColorScheme(true, true);
  });

  it('shows the brand, nav, search, appearance and GitHub in that order', () => {
    render(<SiteHeader />);
    expect(screen.getByRole('link', { name: 'grove' })).toHaveAttribute('href', '/');
    const nav = screen.getByRole('navigation', { name: 'Main' });
    expect(
      within(nav)
        .getAllByRole('link')
        .map((a) => a.textContent),
    ).toEqual(['Docs', 'How it works', 'Agents', 'Changelog']);
    const cluster = [
      screen.getByRole('button', { name: /^Search/ }),
      screen.getByRole('button', { name: /^Appearance:/ }),
      screen.getByRole('link', { name: 'grove on GitHub' }),
    ];
    cluster.slice(1).forEach((el, i) => {
      const before = cluster[i];
      expect(before?.compareDocumentPosition(el)).toBe(Node.DOCUMENT_POSITION_FOLLOWING);
    });
    expect(screen.queryByRole('button', { name: 'Menu' })).not.toBeInTheDocument();
  });

  it('labels the docs page section', () => {
    render(<SiteHeader section="docs · v1" />);
    expect(screen.getByText('docs · v1')).toBeInTheDocument();
    expect(screen.getByRole('link', { name: 'Docs' })).toHaveAttribute('aria-current', 'page');
  });
});

describe('SiteHeader on mobile', () => {
  beforeEach(() => {
    localStorage.clear();
    stubColorScheme(true, false);
  });

  it('shows search and a closed menu button, no desktop nav', () => {
    render(<SiteHeader />);
    expect(menuButton()).toHaveAttribute('aria-expanded', 'false');
    expect(menuButton()).toHaveAttribute('aria-controls', 'mobile-menu');
    expect(screen.getByRole('button', { name: /^Search/ })).toBeInTheDocument();
    expect(screen.queryByRole('navigation', { name: 'Main' })).not.toBeInTheDocument();
  });

  it('opens a panel with links, Appearance and GitHub, and moves focus in', async () => {
    const { user } = render(<SiteHeader />);
    await user.click(menuButton());
    expect(menuButton()).toHaveAttribute('aria-expanded', 'true');
    expect(screen.getByRole('link', { name: 'Docs' })).toHaveFocus();
    expect(screen.getByRole('radiogroup', { name: 'Appearance' })).toBeInTheDocument();
    expect(screen.getByRole('link', { name: 'grove on GitHub' })).toHaveTextContent(
      'grove on GitHub',
    );
    expect(document.body.style.overflow).toBe('hidden');
  });

  it('closes on Escape, returns focus to the button and unlocks scroll', async () => {
    const { user } = render(<SiteHeader />);
    await user.click(menuButton());
    await user.keyboard('{Escape}');
    expect(screen.queryByRole('radiogroup')).not.toBeInTheDocument();
    expect(menuButton()).toHaveFocus();
    expect(document.body.style.overflow).not.toBe('hidden');
  });

  it('closes on an outside click on the backdrop', async () => {
    const { user } = render(<SiteHeader />);
    await user.click(menuButton());
    await user.click(screen.getByRole('button', { name: 'Close menu' }));
    expect(screen.queryByRole('radiogroup')).not.toBeInTheDocument();
    expect(menuButton()).toHaveFocus();
  });

  it('closes when a link is followed and toggles on the button', async () => {
    const { user } = render(<SiteHeader />);
    await user.click(menuButton());
    await user.click(screen.getByRole('link', { name: 'Agents' }));
    expect(screen.queryByRole('radiogroup')).not.toBeInTheDocument();
    await user.click(menuButton());
    await user.click(menuButton());
    expect(screen.queryByRole('radiogroup')).not.toBeInTheDocument();
  });
});

describe('SiteHeader search', () => {
  beforeEach(() => {
    stubColorScheme(true, true);
  });

  it.each(['{Control>}k{/Control}', '{Meta>}k{/Meta}', '/'])(
    'opens with %s and returns focus to the button on Escape',
    async (keys) => {
      const { user } = render(<SiteHeader />);
      await user.keyboard(keys);
      expect(screen.getByRole('dialog', { name: 'Search' })).toBeInTheDocument();
      await user.keyboard('{Escape}');
      expect(screen.queryByRole('dialog')).not.toBeInTheDocument();
      expect(screen.getByRole('button', { name: /^Search/ })).toHaveFocus();
    },
  );

  it('opens from the button', async () => {
    const { user } = render(<SiteHeader />);
    await user.click(screen.getByRole('button', { name: /^Search/ }));
    expect(screen.getByRole('combobox', { name: 'Search grove' })).toHaveFocus();
  });

  it('replaces an open mobile menu', async () => {
    stubColorScheme(true, false);
    const { user } = render(<SiteHeader />);
    await user.click(screen.getByRole('button', { name: 'Menu' }));
    await user.keyboard('{Control>}k{/Control}');
    expect(screen.getByRole('dialog', { name: 'Search' })).toBeInTheDocument();
    expect(screen.queryByRole('radiogroup')).not.toBeInTheDocument();
  });
});
