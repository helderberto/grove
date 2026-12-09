import { LearnFromSessions } from './learn-from-sessions';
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
});
