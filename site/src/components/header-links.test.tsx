import { GitHubLink, NavLinks } from './header-links';
import { links } from '@/data/links';
import { render, screen } from '@/lib/testing-library';

describe('NavLinks', () => {
  it('links the docs and the landing anchors', () => {
    render(<NavLinks docs={false} />);
    expect(screen.getByRole('link', { name: 'Docs' })).toHaveAttribute('href', '/docs/');
    expect(screen.getByRole('link', { name: 'How it works' })).toHaveAttribute('href', '/#how');
    expect(screen.getByRole('link', { name: 'Agents' })).toHaveAttribute('href', '/#agents');
    expect(screen.getByRole('link', { name: 'Docs' })).not.toHaveAttribute('aria-current');
  });

  it('marks Docs as the current page on the docs page', () => {
    render(<NavLinks docs />);
    expect(screen.getByRole('link', { name: 'Docs' })).toHaveAttribute('aria-current', 'page');
  });

  it('calls back when an in-site link is followed', async () => {
    const onNavigate = vi.fn();
    const { user } = render(<NavLinks docs={false} onNavigate={onNavigate} />);
    await user.click(screen.getByRole('link', { name: 'Agents' }));
    expect(onNavigate).toHaveBeenCalledOnce();
  });
});

describe('GitHubLink', () => {
  it('is an icon link named "grove on GitHub"', () => {
    render(<GitHubLink />);
    const link = screen.getByRole('link', { name: 'grove on GitHub' });
    expect(link).toHaveAttribute('href', links.repo);
    expect(link).toHaveTextContent('');
  });

  it('shows its label when labelled', () => {
    render(<GitHubLink labelled />);
    expect(screen.getByRole('link', { name: 'grove on GitHub' })).toHaveTextContent(
      'grove on GitHub',
    );
  });
});
