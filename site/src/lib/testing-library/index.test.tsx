import { render, screen } from '@/lib/testing-library';

describe('customRender', () => {
  it('renders and returns a user-event instance', async () => {
    const { user } = render(<button type="button">go</button>);
    await user.click(screen.getByRole('button', { name: 'go' }));
    expect(screen.getByRole('button', { name: 'go' })).toBeInTheDocument();
  });
});
