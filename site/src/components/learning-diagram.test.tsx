import { LearningDiagram } from './learning-diagram';
import { render, screen } from '@/lib/testing-library';

describe('LearningDiagram', () => {
  it('shows the loop from sessions to AGENTS.md and back, wide and stacked', () => {
    render(<LearningDiagram />);
    expect(screen.getAllByRole('img', { name: /proposes AGENTS\.md lines/ })).toHaveLength(2);
    expect(screen.getByText(/grove stores nothing new/).tagName).toBe('FIGCAPTION');
    expect(screen.getAllByText(/next sessions start with what you learned/)).toHaveLength(2);
  });
});
