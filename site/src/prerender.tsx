import { StrictMode } from 'react';
import { renderToString } from 'react-dom/server';
import { DocsPage } from './docs/docs-page';
import { Landing } from './landing/landing';

const pages = { landing: Landing, docs: DocsPage };
const emptyRoot = '<div id="root"></div>';

interface Options {
  template: string;
  page: keyof typeof pages;
}

export function pageHtml({ template, page }: Options): string {
  if (!template.includes(emptyRoot)) {
    throw new Error('template has no empty #root');
  }
  const Page = pages[page];
  const body = renderToString(
    <StrictMode>
      <Page />
    </StrictMode>,
  );
  return template.replace(emptyRoot, `<div id="root">${body}</div>`);
}
