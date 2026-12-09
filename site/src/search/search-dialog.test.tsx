import { SearchDialog } from './search-dialog';
import { render, screen } from '@/lib/testing-library';

const input = () => screen.getByRole('combobox', { name: 'Search grove' });
const options = () => screen.getAllByRole('option');

function stubLocation(pathname = '/docs/') {
  const location = { href: `http://localhost${pathname}`, pathname, hash: '', assign: vi.fn() };
  vi.stubGlobal('location', location);
  return location;
}

describe('SearchDialog', () => {
  beforeEach(() => {
    stubLocation();
  });

  it('is a modal dialog with a focused, labelled input and a listbox', () => {
    render(<SearchDialog onClose={() => {}} />);
    expect(screen.getByRole('dialog', { name: 'Search' })).toHaveAttribute('aria-modal', 'true');
    expect(input()).toHaveFocus();
    expect(screen.getByRole('listbox', { name: 'Results' })).toBeInTheDocument();
    expect(document.body.style.overflow).toBe('hidden');
  });

  it('suggests sections before typing and announces the count', () => {
    render(<SearchDialog onClose={() => {}} />);
    expect(options()).toHaveLength(8);
    expect(screen.getByRole('status')).toHaveTextContent('8 suggested results');
  });

  it('filters as you type, highlights matches and announces the count', async () => {
    const { user } = render(<SearchDialog onClose={() => {}} />);
    await user.type(input(), 'vim');
    expect(screen.getByRole('status')).toHaveTextContent(/\d+ results?/);
    expect(document.querySelector('mark')).toHaveTextContent(/vim/i);
    expect(options()[0]).toHaveTextContent('Vim keymap');
  });

  it('reports no results', async () => {
    const { user } = render(<SearchDialog onClose={() => {}} />);
    await user.type(input(), 'qqqqqq');
    expect(screen.getByRole('status')).toHaveTextContent('No results');
    expect(screen.queryAllByRole('option')).toHaveLength(0);
    expect(screen.getByText(/Nothing matches/)).toBeInTheDocument();
    expect(input()).not.toHaveAttribute('aria-activedescendant');
  });

  it('moves the active option with the arrow keys and wraps', async () => {
    const { user } = render(<SearchDialog onClose={() => {}} />);
    expect(options()[0]).toHaveAttribute('aria-selected', 'true');
    expect(input()).toHaveAttribute('aria-activedescendant', options()[0]?.id);
    await user.keyboard('{ArrowDown}');
    expect(options()[1]).toHaveAttribute('aria-selected', 'true');
    expect(input()).toHaveAttribute('aria-activedescendant', options()[1]?.id);
    await user.keyboard('{ArrowUp}{ArrowUp}');
    expect(options()[7]).toHaveAttribute('aria-selected', 'true');
    await user.keyboard('{ArrowDown}');
    expect(options()[0]).toHaveAttribute('aria-selected', 'true');
  });

  it('goes to the active result on Enter and closes', async () => {
    const onClose = vi.fn();
    const location = stubLocation('/docs/');
    const { user } = render(<SearchDialog onClose={onClose} />);
    await user.keyboard('{ArrowDown}{Enter}');
    expect(location.hash).toBe('#quick-start');
    expect(onClose).toHaveBeenCalledOnce();
  });

  it('loads another page when the result lives there', async () => {
    const location = stubLocation('/docs/');
    const { user } = render(<SearchDialog onClose={() => {}} />);
    await user.type(input(), 'trunk');
    await user.keyboard('{Enter}');
    expect(location.assign).toHaveBeenCalled();
  });

  it('goes to a clicked result', async () => {
    const location = stubLocation('/docs/');
    const { user } = render(<SearchDialog onClose={() => {}} />);
    await user.click(screen.getByRole('option', { name: /Flags/ }));
    expect(location.hash).toBe('#flags');
  });

  it('follows the mouse', async () => {
    const { user } = render(<SearchDialog onClose={() => {}} />);
    await user.hover(options()[3] ?? document.body);
    expect(options()[3]).toHaveAttribute('aria-selected', 'true');
  });

  it('closes on Escape and on an outside click', async () => {
    const onClose = vi.fn();
    const { user } = render(<SearchDialog onClose={onClose} />);
    await user.keyboard('{Escape}');
    expect(onClose).toHaveBeenCalledTimes(1);
    await user.click(document.body);
    expect(onClose).toHaveBeenCalledTimes(2);
  });

  it('keeps focus in the input on Tab', async () => {
    const { user } = render(<SearchDialog onClose={() => {}} />);
    await user.tab();
    expect(input()).toHaveFocus();
  });
});
