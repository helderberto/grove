import { Highlight } from './highlight';
import { render, screen } from '@/lib/testing-library';

describe('Highlight', () => {
  it('wraps each matched word in <mark>, case-insensitively', () => {
    const { baseElement } = render(<Highlight text="Group sessions by repo" query="GROUP repo" />);
    expect(screen.getAllByRole('mark').map((m) => m.textContent)).toEqual(['Group', 'repo']);
    expect(baseElement).toHaveTextContent('Group sessions by repo');
  });

  it('leaves text alone without a query', () => {
    render(<Highlight text="plain" query=" " />);
    expect(screen.queryByRole('mark')).not.toBeInTheDocument();
    expect(screen.getByText('plain')).toBeInTheDocument();
  });

  it('treats regex characters literally', () => {
    render(<Highlight text="a (b) --x" query="(b" />);
    expect(screen.getByRole('mark')).toHaveTextContent('(b');
  });
});
