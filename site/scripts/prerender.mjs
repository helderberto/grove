import { readFile, rm, writeFile } from 'node:fs/promises';
import { resolve } from 'node:path';
import { pathToFileURL } from 'node:url';

const ssr = pathToFileURL(resolve('dist-ssr', 'prerender.js')).href;
const { pageHtml } = await import(ssr);

const pages = [
  ['dist/index.html', 'landing'],
  ['dist/docs/index.html', 'docs'],
];

for (const [file, page] of pages) {
  const template = await readFile(file, 'utf8');
  await writeFile(file, pageHtml({ template, page }));
}

await rm('dist-ssr', { recursive: true, force: true });
