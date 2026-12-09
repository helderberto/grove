import { SectionsMcp } from './sections-mcp';
import { mcpTools } from '@/data/reference';
import { render, screen } from '@/lib/testing-library';

describe('SectionsMcp', () => {
  it('has the anchored heading the nav links to', () => {
    render(<SectionsMcp />);
    expect(screen.getByRole('heading', { name: 'Use grove from your AI app' })).toHaveAttribute(
      'id',
      'mcp',
    );
  });

  it.each(mcpTools.map(([name]) => name))('documents the %s tool', (name) => {
    render(<SectionsMcp />);
    expect(screen.getByText(name)).toBeInTheDocument();
  });

  it('shows the setup for each app', () => {
    render(<SectionsMcp />);
    expect(screen.getByText(/claude mcp add grove -- grove mcp/)).toBeInTheDocument();
    expect(screen.getByText(/claude_desktop_config.json/)).toBeInTheDocument();
    expect(screen.getByText(/\.cursor\/mcp\.json/)).toBeInTheDocument();
  });

  it('says remote MCP apps are unsupported', () => {
    render(<SectionsMcp />);
    expect(screen.getByText(/ChatGPT connectors, are not supported/)).toBeInTheDocument();
  });
});
