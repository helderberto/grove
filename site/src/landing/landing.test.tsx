import { Landing } from './landing';
import { agents } from '@/data/agents';
import { render, screen, within } from '@/lib/testing-library';

describe('Landing', () => {
  it('leads with the offer and the install command', () => {
    render(<Landing />);
    expect(screen.getByRole('heading', { level: 1 })).toHaveTextContent(
      'Pick up where your coding agents left off.',
    );
    expect(screen.getByRole('button', { name: 'Copy' })).toBeInTheDocument();
  });

  it('embeds the working picker demo', () => {
    render(<Landing />);
    expect(screen.getByRole('textbox', { name: 'Filter sessions' })).toBeInTheDocument();
  });

  it.each(agents.map((a) => [a.name, a.resume]))('shows how %s resumes', (_, resume) => {
    render(<Landing />);
    expect(within(screen.getByRole('table')).getByText(resume)).toBeInTheDocument();
  });

  it('links to the docs', () => {
    render(<Landing />);
    expect(screen.getByRole('link', { name: 'Read the docs' })).toHaveAttribute('href', '/docs/');
  });

  it('says sessions stay local', () => {
    render(<Landing />);
    expect(screen.getByRole('heading', { name: /never leave your machine/ })).toBeInTheDocument();
  });

  it('introduces grove mcp and links to the learning docs', () => {
    render(<Landing />);
    expect(screen.getByRole('heading', { name: /learn from your sessions/ })).toBeInTheDocument();
    expect(screen.getByRole('link', { name: /learn from your sessions/ })).toHaveAttribute(
      'href',
      '/docs/#learn',
    );
  });
});
