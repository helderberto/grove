import { SectionsLocalFirst } from './sections-local-first';
import { render, screen } from '@/lib/testing-library';

describe('SectionsLocalFirst', () => {
  it('lists what grove does not do', () => {
    render(<SectionsLocalFirst />);
    expect(screen.getByRole('heading', { name: 'Local-first' })).toHaveAttribute(
      'id',
      'local-first',
    );
    expect(screen.getAllByRole('listitem')).toHaveLength(4);
    expect(screen.getByText(/No network calls/)).toBeInTheDocument();
  });
});
