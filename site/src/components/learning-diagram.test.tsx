import { LearningDiagram } from './learning-diagram';
import { render, screen } from '@/lib/testing-library';

describe('LearningDiagram', () => {
  it('shows the loop from sessions to AGENTS.md and back', () => {
    render(<LearningDiagram />);
    expect(screen.getByRole('img', { name: /proposes AGENTS\.md lines/ })).toBeInTheDocument();
    expect(screen.getByText(/grove stores nothing new/).tagName).toBe('FIGCAPTION');
    expect(screen.getByText(/next sessions start with what you learned/)).toBeInTheDocument();
  });
});
