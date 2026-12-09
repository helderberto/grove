import { act } from '@testing-library/react';
import { useScrolled } from './use-scrolled';
import { render, screen } from '@/lib/testing-library';

function Probe() {
  return <p>{useScrolled() ? 'scrolled' : 'top'}</p>;
}

describe('useScrolled', () => {
  it('flips once the page scrolls past the threshold', () => {
    vi.stubGlobal('scrollY', 0);
    render(<Probe />);
    expect(screen.getByText('top')).toBeInTheDocument();
    vi.stubGlobal('scrollY', 120);
    act(() => {
      window.dispatchEvent(new Event('scroll'));
    });
    expect(screen.getByText('scrolled')).toBeInTheDocument();
  });
});
