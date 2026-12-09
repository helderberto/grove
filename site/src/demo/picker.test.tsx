import { demoSessions } from './sessions';
import { Picker } from './picker';
import { stubColorScheme } from '@/lib/media-stub';
import { render, screen, within, waitFor } from '@/lib/testing-library';

const rows = () => within(screen.getByRole('list', { name: 'Sessions' })).queryAllByRole('button');
const pressed = () => rows().findIndex((r) => r.getAttribute('aria-pressed') === 'true');
const preview = () => screen.getByRole('region', { name: 'Selected session' });
const filter = () => screen.getByRole('textbox', { name: 'Filter sessions' });

describe('Picker', () => {
  describe('rendering', () => {
    it('lists every sample session and previews the first', () => {
      render(<Picker />);
      expect(rows()).toHaveLength(demoSessions.length);
      expect(preview()).toHaveTextContent(demoSessions[0]?.last ?? '');
    });
  });

  describe('user interactions', () => {
    it('filters by field term as you type', async () => {
      const { user } = render(<Picker />);
      await user.type(filter(), 'agent:codex');
      expect(rows()).toHaveLength(1);
      expect(screen.getByRole('status')).toHaveTextContent(`1/${demoSessions.length}`);
      expect(preview()).toHaveTextContent('codex resume <id>');
    });

    it('selects with a click and with arrow keys', async () => {
      const { user } = render(<Picker />);
      await user.click(screen.getByRole('button', { name: /rate limiter/ }));
      expect(pressed()).toBe(2);
      await user.type(filter(), '{ArrowDown}');
      expect(pressed()).toBe(3);
      expect(preview()).toHaveTextContent(demoSessions[3]?.last ?? '');
      await user.type(filter(), '{ArrowUp}{ArrowUp}{ArrowUp}{ArrowUp}{ArrowUp}');
      expect(pressed()).toBe(0);
    });
  });

  describe('theme switcher', () => {
    const themeSelect = () => screen.getByRole('combobox', { name: 'Theme' });
    const demo = () => screen.getByRole('group', { name: 'Picker demo' });

    it('starts on branch with the site palette', () => {
      render(<Picker />);
      expect(themeSelect()).toHaveValue('branch');
      expect(demo().style.getPropertyValue('--accent')).toBe('');
    });

    it('defaults to catppuccin-latte in light and branch in dark', () => {
      stubColorScheme(false);
      const { unmount } = render(<Picker />);
      expect(themeSelect()).toHaveValue('catppuccin-latte');
      expect(demo()).toHaveAttribute('data-theme', 'light');
      unmount();
      stubColorScheme(true);
      render(<Picker />);
      expect(themeSelect()).toHaveValue('branch');
      expect(demo()).toHaveAttribute('data-theme', 'dark');
    });

    it('keeps the visitor choice when the appearance changes', async () => {
      const media = stubColorScheme(true);
      const { user } = render(<Picker />);
      await user.selectOptions(themeSelect(), 'nord');
      media.setDark(false);
      await waitFor(() => expect(themeSelect()).toHaveValue('nord'));
    });

    it('groups the themes by variant', () => {
      render(<Picker />);
      expect(screen.getByRole('group', { name: 'Dark' })).toBeInTheDocument();
      expect(screen.getByRole('group', { name: 'Light' })).toBeInTheDocument();
    });

    it('repaints only the demo with the chosen theme', async () => {
      const { user } = render(<Picker />);
      await user.selectOptions(themeSelect(), 'solarized-light');
      const style = demo().style;
      expect(style.getPropertyValue('--bg-raised')).toBe('#FDF6E3');
      expect(style.getPropertyValue('--accent')).not.toBe('');
      expect(style.getPropertyValue('--agent-claude')).not.toBe('');
      expect(document.documentElement.style.getPropertyValue('--accent')).toBe('');
    });

    it('returns to the site palette when branch is chosen again', async () => {
      const { user } = render(<Picker />);
      await user.selectOptions(themeSelect(), 'nord');
      await user.selectOptions(themeSelect(), 'branch');
      expect(demo().style.getPropertyValue('--accent')).toBe('');
    });
  });

  describe('edge cases', () => {
    it('shows no matches', async () => {
      const { user } = render(<Picker />);
      await user.type(filter(), 'zzzz');
      expect(rows()).toHaveLength(0);
      expect(screen.getByText('no matches')).toBeInTheDocument();
    });
  });
});
