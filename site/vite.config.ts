import { resolve } from 'node:path';

import { reactApp } from '@helderberto/vite-config/react-app';
import { defineConfig, mergeConfig } from 'vite';

export default mergeConfig(
  reactApp({ root: import.meta.dirname }),
  defineConfig({
    resolve: { alias: { '#': resolve(import.meta.dirname, '..') } },
    server: { fs: { allow: ['..'] } },
    build: {
      rollupOptions: {
        input: {
          main: resolve(import.meta.dirname, 'index.html'),
          docs: resolve(import.meta.dirname, 'docs/index.html'),
        },
      },
    },
  }),
);
