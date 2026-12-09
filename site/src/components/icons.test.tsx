import {
  CheckIcon,
  CloseIcon,
  CopyIcon,
  GitHubIcon,
  MenuIcon,
  MonitorIcon,
  MoonIcon,
  SearchIcon,
  SunIcon,
} from './icons';
import { render } from '@/lib/testing-library';

describe('icons', () => {
  it.each([
    ['sun', SunIcon],
    ['moon', MoonIcon],
    ['monitor', MonitorIcon],
    ['search', SearchIcon],
    ['menu', MenuIcon],
    ['close', CloseIcon],
    ['check', CheckIcon],
    ['copy', CopyIcon],
    ['github', GitHubIcon],
  ])('%s is decorative and sized', (_, Icon) => {
    const { baseElement } = render(<Icon size={18} />);
    const svg = baseElement.querySelector('svg');
    expect(svg).toHaveAttribute('aria-hidden', 'true');
    expect(svg).toHaveAttribute('width', '18');
  });
});
