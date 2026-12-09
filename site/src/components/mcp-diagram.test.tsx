import { McpDiagram } from './mcp-diagram';
import { render, screen } from '@/lib/testing-library';

describe('McpDiagram', () => {
  it('claims grove mcp stays on your machine', () => {
    render(<McpDiagram />);
    expect(screen.getByRole('img', { name: /grove mcp.*secrets masked/ })).toBeInTheDocument();
    expect(screen.getByText(/grove opens no port/).tagName).toBe('FIGCAPTION');
    expect(screen.getByText('answers, secrets masked')).toBeInTheDocument();
  });
});
