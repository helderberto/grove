type Listener = () => void;

export interface MediaStub {
  setDark: (dark: boolean) => void;
}

export function stubColorScheme(initialDark: boolean, wide = true): MediaStub {
  const listeners = new Set<Listener>();
  const install = (dark: boolean) => {
    vi.stubGlobal('matchMedia', (query: string) => ({
      matches: query.includes('prefers-color-scheme') ? dark : wide,
      media: query,
      addEventListener: (_: string, fn: Listener) => listeners.add(fn),
      removeEventListener: (_: string, fn: Listener) => listeners.delete(fn),
    }));
  };
  install(initialDark);
  return {
    setDark(next) {
      install(next);
      listeners.forEach((fn) => fn());
    },
  };
}
