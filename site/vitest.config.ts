import { reactApp } from '@helderberto/vitest-config/react-app';
import { defineConfig, mergeConfig } from 'vitest/config';

import viteConfig from './vite.config';

export default mergeConfig(
  mergeConfig(viteConfig, reactApp),
  defineConfig({ test: { setupFiles: ['./src/vitest-setup.ts'] } }),
);
