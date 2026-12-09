import { LocalFirst } from './local-first';
import { render, screen } from '@/lib/testing-library';

describe('LocalFirst', () => {
  it('states that nothing leaves the machine', () => {
    render(<LocalFirst />);
    expect(screen.getByRole('heading', { name: /never leave your machine/ })).toBeInTheDocument();
    expect(screen.getAllByRole('listitem')).toHaveLength(4);
    expect(screen.getByText(/no network calls/)).toBeInTheDocument();
  });
});
