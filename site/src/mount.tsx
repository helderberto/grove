import { StrictMode, type ReactNode } from 'react';
import { createRoot } from 'react-dom/client';
import './setup';

export function mount(page: ReactNode) {
  const root = document.getElementById('root');
  if (!root) {
    throw new Error('missing #root');
  }
  createRoot(root).render(<StrictMode>{page}</StrictMode>);
}
