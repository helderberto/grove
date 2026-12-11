import { useRef } from 'react';
import { useThemeVars } from './use-theme-vars';
import { themes } from '@/data/themes';
import { render, screen } from '@/lib/testing-library';

const nord = themes.find((t) => t.name === 'nord');
const branch = themes.find((t) => t.name === 'branch');

interface ProbeProps {
  theme: NonNullable<typeof nord>;
}

function Probe({ theme }: Readonly<ProbeProps>) {
  const ref = useRef<HTMLDivElement>(null);
  useThemeVars(ref, theme);
  return <div ref={ref} data-testid="box" />;
}

describe('useThemeVars', () => {
  it('sets the theme colors as custom properties on the element', () => {
    if (!nord) {
      throw new Error('nord missing');
    }
    render(<Probe theme={nord} />);
    expect(screen.getByTestId('box').style.getPropertyValue('--accent')).toBe('#88C0D0');
  });

  it('leaves the site palette alone for branch', () => {
    if (!branch) {
      throw new Error('branch missing');
    }
    render(<Probe theme={branch} />);
    expect(screen.getByTestId('box').style.getPropertyValue('--accent')).toBe('');
  });

  it('drops the properties again when the theme returns to branch', () => {
    if (!nord || !branch) {
      throw new Error('themes missing');
    }
    const { rerender } = render(<Probe theme={nord} />);
    rerender(<Probe theme={branch} />);
    expect(screen.getByTestId('box').style.getPropertyValue('--accent')).toBe('');
  });
});
