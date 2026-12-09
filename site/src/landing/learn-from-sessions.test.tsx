import { LearnFromSessions } from './learn-from-sessions';
import { learnPrompts } from '@/data/learn-prompts';
import { render, screen } from '@/lib/testing-library';

describe('LearnFromSessions', () => {
  it('introduces grove mcp with the learning loop and a docs link', () => {
    render(<LearnFromSessions />);
    expect(screen.getByRole('heading', { name: /learn from your sessions/ })).toBeInTheDocument();
    expect(screen.getByRole('figure')).toBeInTheDocument();
    expect(screen.getByRole('link', { name: /learn from your sessions/ })).toHaveAttribute(
      'href',
      '/docs/#learn',
    );
  });

  it('shows four copyable example prompts', async () => {
    const { user } = render(<LearnFromSessions />);
    const cards = screen.getAllByRole('listitem');
    expect(cards).toHaveLength(4);
    expect(screen.getByRole('heading', { name: 'See hotspots' })).toBeInTheDocument();
    await user.click(screen.getByRole('button', { name: 'Copy Find a past session' }));
    await expect(navigator.clipboard.readText()).resolves.toBe(
      learnPrompts.find((p) => p.title === 'Find a past session')?.prompt,
    );
  });
});
