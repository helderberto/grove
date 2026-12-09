import { demoSessions } from './sessions';
import { Picker } from './picker';
import { render, screen, within } from '@/lib/testing-library';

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

  describe('edge cases', () => {
    it('shows no matches', async () => {
      const { user } = render(<Picker />);
      await user.type(filter(), 'zzzz');
      expect(rows()).toHaveLength(0);
      expect(screen.getByText('no matches')).toBeInTheDocument();
    });
  });
});
