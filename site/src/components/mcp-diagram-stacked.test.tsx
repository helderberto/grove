import { McpStacked } from './mcp-diagram-stacked';
import { render, screen } from '@/lib/testing-library';

describe('McpStacked', () => {
  it('names the drawing and keeps every label', () => {
    render(<McpStacked label="Stacked mcp" />);
    expect(screen.getByRole('img', { name: 'Stacked mcp' })).toBeInTheDocument();
    ['reads', 'asks', 'answers, secrets masked', 'prompts', 'YOUR MACHINE'].forEach((t) => {
      expect(screen.getByText(t)).toBeInTheDocument();
    });
  });
});
