import { ArrowHeads, Box, Drawing, Figure } from './diagram-parts';
import { render, screen } from '@/lib/testing-library';

describe('Figure', () => {
  it('names each drawing and shows one caption', () => {
    render(
      <Figure caption="A caption">
        <Drawing label="Wide claim" viewBox="0 0 10 10" variant="wide">
          <ArrowHeads prefix="t" />
          <Box
            x={0}
            y={0}
            width={10}
            height={10}
            title="Box title"
            lines={['one', 'two']}
            compact
          />
        </Drawing>
        <Drawing label="Stacked claim" viewBox="0 0 10 10" variant="stacked">
          <ArrowHeads prefix="ts" />
        </Drawing>
      </Figure>,
    );
    expect(screen.getByRole('figure')).toBeInTheDocument();
    expect(screen.getByRole('img', { name: 'Wide claim' })).toBeInTheDocument();
    expect(screen.getByRole('img', { name: 'Stacked claim' })).toBeInTheDocument();
    expect(screen.getByText('A caption').tagName).toBe('FIGCAPTION');
    expect(screen.getByText('two')).toBeInTheDocument();
  });
});
