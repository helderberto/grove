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
    expect(screen.getByRole('cell', { name })).toBeInTheDocument();
  });

  it('shows the setup for each app', () => {
    render(<SectionsMcp />);
    expect(screen.getByText(/claude mcp add --scope user grove -- grove mcp/)).toBeInTheDocument();
    expect(screen.getByText(/claude_desktop_config.json/)).toBeInTheDocument();
    expect(screen.getByText(/\.cursor\/mcp\.json/)).toBeInTheDocument();
  });

  it('says remote MCP apps are unsupported', () => {
    render(<SectionsMcp />);
    expect(screen.getByText(/ChatGPT connectors, are not supported/)).toBeInTheDocument();
  });

  it('draws grove mcp on your machine and the learning loop', () => {
    render(<SectionsMcp />);
    expect(screen.getAllByRole('figure')).toHaveLength(2);
    expect(screen.getAllByRole('img', { name: /grove mcp.*secrets masked/ })).toHaveLength(2);
    expect(screen.getAllByRole('img', { name: /proposes AGENTS\.md lines/ })).toHaveLength(2);
  });

  it('lists paste-ready prompts under the learn heading', () => {
    render(<SectionsMcp />);
    expect(screen.getByRole('heading', { name: 'Learn from your sessions' })).toHaveAttribute(
      'id',
      'learn',
    );
    expect(screen.getAllByRole('listitem')).toHaveLength(5);
    expect(screen.getByText(/propose AGENTS\.md rules for things I corrected/)).toBeInTheDocument();
    expect(
      screen.getByText(/you review the diff before anything lands/, { exact: false }),
    ).toBeInTheDocument();
  });
});
