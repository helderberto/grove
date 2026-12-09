import { appearanceOptions, AppearanceIcon } from './appearance-options';
import { render } from '@/lib/testing-library';

describe('appearance options', () => {
  it('offers System, Light and Dark in order', () => {
    expect(appearanceOptions.map((o) => o.label)).toEqual(['System', 'Light', 'Dark']);
  });

  it.each(appearanceOptions.map((o) => o.value))('draws an icon for %s', (value) => {
    const { baseElement } = render(<AppearanceIcon value={value} />);
    expect(baseElement.querySelector('svg')).toBeInTheDocument();
  });
});
