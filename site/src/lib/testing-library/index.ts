import { render, type RenderOptions } from '@testing-library/react';
import userEvent, { type UserEvent } from '@testing-library/user-event';
import type { ReactElement } from 'react';

export { screen, waitFor, within } from '@testing-library/react';

type UserOptions = Parameters<typeof userEvent.setup>[0];

interface Options extends RenderOptions {
  user?: UserOptions;
}

export function customRender(
  ui: ReactElement,
  options: Options = {},
): ReturnType<typeof render> & { user: UserEvent } {
  const { user: userOptions, ...renderOptions } = options;
  const user = userEvent.setup(userOptions);
  return { user, ...render(ui, renderOptions) };
}

export { customRender as render };
