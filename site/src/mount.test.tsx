import { act } from 'react';
import { renderToString } from 'react-dom/server';
import { mount } from './mount';

const Page = () => <h1>grove</h1>;

describe('mount', () => {
  afterEach(() => {
    document.body.innerHTML = '';
  });

  it('hydrates prerendered markup instead of replacing it', async () => {
    document.body.innerHTML = `<div id="root">${renderToString(<Page />)}</div>`;
    const heading = document.querySelector('h1');
    await act(async () => {
      mount(<Page />);
    });
    expect(document.querySelector('h1')).toBe(heading);
  });

  it('renders into an empty root', async () => {
    document.body.innerHTML = '<div id="root"></div>';
    await act(async () => {
      mount(<Page />);
    });
    expect(document.querySelector('h1')).toHaveTextContent('grove');
  });
});
