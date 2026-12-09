import { ArrowHeads, Box, Figure } from './diagram-parts';
import { render, screen } from '@/lib/testing-library';

describe('Figure', () => {
  it('names the drawing and shows the caption', () => {
    render(
      <Figure label="A claim" caption="A caption" viewBox="0 0 10 10">
        <ArrowHeads prefix="t" />
        <Box x={0} y={0} width={10} height={10} title="Box title" lines={['one', 'two']} />
      </Figure>,
    );
    expect(screen.getByRole('figure')).toBeInTheDocument();
    expect(screen.getByRole('img', { name: 'A claim' })).toBeInTheDocument();
    expect(screen.getByText('A caption').tagName).toBe('FIGCAPTION');
    expect(screen.getByText('Box title')).toBeInTheDocument();
    expect(screen.getByText('two')).toBeInTheDocument();
  });

  it('puts a focusable scroll region around the drawing', () => {
    render(
      <Figure label="A claim" caption="c" viewBox="0 0 10 10">
        <ArrowHeads prefix="t" />
      </Figure>,
    );
    expect(screen.getByRole('region', { name: /scrolls sideways/ })).toHaveAttribute(
      'tabindex',
      '0',
    );
  });
});
