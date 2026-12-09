import { CopyCommand } from './copy-command';
import { render, screen } from '@/lib/testing-library';

const command = 'brew install helderberto/tap/grove';

describe('CopyCommand', () => {
  describe('rendering', () => {
    it('announces its label changes', () => {
      render(<CopyCommand command={command} />);
      expect(screen.getByRole('status')).toBeInTheDocument();
    });
  });

  describe('user interactions', () => {
    afterEach(() => {
      vi.useRealTimers();
    });

    it('copies the command and confirms', async () => {
      const { user } = render(<CopyCommand command={command} />);
      await user.click(screen.getByRole('button', { name: 'Copy' }));
      await expect(navigator.clipboard.readText()).resolves.toBe(command);
      expect(screen.getByRole('button', { name: 'Copied' })).toBeInTheDocument();
    });

    it('goes back to Copy after two seconds', async () => {
      vi.useFakeTimers({ shouldAdvanceTime: true });
      const { user } = render(<CopyCommand command={command} />, {
        user: { advanceTimers: vi.advanceTimersByTime },
      });
      await user.click(screen.getByRole('button', { name: 'Copy' }));
      vi.advanceTimersByTime(2000);
      expect(await screen.findByRole('button', { name: 'Copy' })).toBeInTheDocument();
    });
  });

  describe('edge cases', () => {
    it('asks for a manual copy when the clipboard refuses', async () => {
      const { user } = render(<CopyCommand command={command} />);
      vi.spyOn(navigator.clipboard, 'writeText').mockRejectedValue(new Error('denied'));
      await user.click(screen.getByRole('button', { name: 'Copy' }));
      expect(await screen.findByRole('button', { name: 'Select and copy' })).toBeInTheDocument();
    });
  });
});
