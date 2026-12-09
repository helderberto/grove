import { CopyCommand } from './copy-command';
import { render, screen } from '@/lib/testing-library';

describe('CopyCommand', () => {
  it('copies the command and confirms', async () => {
    const { user } = render(<CopyCommand command="brew install helderberto/tap/grove" />);
    await user.click(screen.getByRole('button', { name: 'Copy' }));
    await expect(navigator.clipboard.readText()).resolves.toBe(
      'brew install helderberto/tap/grove',
    );
    expect(screen.getByRole('button', { name: 'Copied' })).toBeInTheDocument();
  });
});
