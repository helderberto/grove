import { CopyCommand } from './copy-command';
import { render, screen } from '@/lib/testing-library';

const command = 'brew install helderberto/tap/grove';

describe('CopyCommand', () => {
  describe('rendering', () => {
    it('is an icon button with no visible text until copied', () => {
      render(<CopyCommand command={command} />);
      const button = screen.getByRole('button', { name: 'Copy' });
      expect(button).toHaveTextContent('');
      expect(button).toHaveAttribute('data-state', 'idle');
    });

    it('names the button after what it copies', () => {
      render(<CopyCommand command={command} name="the install command" />);
      expect(screen.getByRole('button', { name: 'Copy the install command' })).toBeInTheDocument();
    });

    it('announces its label changes', () => {
      render(<CopyCommand command={command} />);
      expect(screen.getByRole('status')).toBeInTheDocument();
    });
  });

  describe('user interactions', () => {
    it('copies the command and confirms', async () => {
      const { user } = render(<CopyCommand command={command} />);
      await user.click(screen.getByRole('button', { name: 'Copy' }));
      await expect(navigator.clipboard.readText()).resolves.toBe(command);
      const button = screen.getByRole('button', { name: 'Copied' });
      expect(button).toHaveAttribute('data-state', 'copied');
      expect(button).toHaveTextContent('Copied');
    });

    it('goes back to Copy after the reset delay', async () => {
      const { user } = render(<CopyCommand command={command} resetAfterMs={200} />);
      await user.click(screen.getByRole('button', { name: 'Copy' }));
      expect(screen.getByRole('button', { name: 'Copied' })).toBeInTheDocument();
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
