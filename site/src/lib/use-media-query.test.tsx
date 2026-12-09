import { renderToString } from 'react-dom/server';
import { useMediaQuery } from './use-media-query';
import { render, screen } from '@/lib/testing-library';

function Probe() {
  return <p>{useMediaQuery('(min-width: 48rem)') ? 'wide' : 'narrow'}</p>;
}

describe('useMediaQuery', () => {
  it.each([
    [true, 'wide'],
    [false, 'narrow'],
  ])('reads matches=%s', (matches, text) => {
    vi.stubGlobal('matchMedia', () => ({
      matches,
      addEventListener: () => {},
      removeEventListener: () => {},
    }));
    render(<Probe />);
    expect(screen.getByText(text)).toBeInTheDocument();
  });

  it.each([
    [undefined, 'wide'],
    [false, 'narrow'],
  ])('prerenders with serverValue=%s as %s', (serverValue, text) => {
    function Server() {
      return <p>{useMediaQuery('(min-width: 48rem)', serverValue) ? 'wide' : 'narrow'}</p>;
    }
    expect(renderToString(<Server />)).toContain(text);
  });
});
