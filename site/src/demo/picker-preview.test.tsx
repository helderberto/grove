import { PickerPreview } from './picker-preview';
import { agents } from '@/data/agents';
import type { DemoSession } from './filter';
import { demoSessions } from './sessions';
import { render, screen } from '@/lib/testing-library';

describe('PickerPreview', () => {
  it('keeps the agent name in text color and marks the agent with a swatch', () => {
    const [session] = demoSessions as [DemoSession];
    const agent = agents.find((a) => a.id === session.agent);
    render(<PickerPreview session={session} agent={agent} />);
    const name = screen.getByText(session.agent, { selector: 'dd' });
    expect(name).not.toHaveAttribute('style');
    expect(screen.getByTestId('agent-swatch')).toHaveStyle({ color: agent?.color });
  });
});
