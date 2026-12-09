import { navigate } from './navigate';

describe('navigate', () => {
  it('sets the hash on the same page', () => {
    const location = {
      href: 'http://localhost/docs/',
      pathname: '/docs/',
      hash: '',
      assign: vi.fn(),
    };
    vi.stubGlobal('location', location);
    navigate('/docs/#flags');
    expect(location.hash).toBe('#flags');
    expect(location.assign).not.toHaveBeenCalled();
  });

  it('loads another page', () => {
    const location = {
      href: 'http://localhost/docs/',
      pathname: '/docs/',
      hash: '',
      assign: vi.fn(),
    };
    vi.stubGlobal('location', location);
    navigate('/#how');
    expect(location.assign).toHaveBeenCalledWith('/#how');
  });
});
