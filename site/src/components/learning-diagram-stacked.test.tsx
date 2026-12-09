import { LearningStacked } from './learning-diagram-stacked';
import { render, screen } from '@/lib/testing-library';

describe('LearningStacked', () => {
  it('names the drawing and shows the four steps', () => {
    render(<LearningStacked label="Stacked loop" />);
    expect(screen.getByRole('img', { name: 'Stacked loop' })).toBeInTheDocument();
    ['Your sessions', 'It spots patterns', 'It proposes AGENTS.md lines'].forEach((t) => {
      expect(screen.getByText(t)).toBeInTheDocument();
    });
  });
});
