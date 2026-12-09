import { McpDiagram } from './mcp-diagram';
import { render, screen } from '@/lib/testing-library';

describe('McpDiagram', () => {
  it('claims grove mcp stays on your machine, wide and stacked', () => {
    render(<McpDiagram />);
    expect(screen.getAllByRole('img', { name: /grove mcp.*secrets masked/ })).toHaveLength(2);
    expect(screen.getByText(/grove opens no port/).tagName).toBe('FIGCAPTION');
    expect(screen.getAllByText('answers, secrets masked')).toHaveLength(2);
  });
});
