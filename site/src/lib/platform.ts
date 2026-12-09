import { useSyncExternalStore } from 'react';

interface NavigatorWithData {
  userAgentData?: { platform?: string };
  platform?: string;
  userAgent?: string;
}

const apple = /mac|iphone|ipad|ipod/i;

export function isApplePlatform(nav: NavigatorWithData = navigator): boolean {
  const platform = nav.userAgentData?.platform ?? nav.platform ?? '';
  return apple.test(platform || nav.userAgent || '');
}

export function shortcutLabel(nav?: NavigatorWithData): string {
  return isApplePlatform(nav) ? '⌘K' : 'Ctrl K';
}

const noSubscribe = () => () => {};

export function useShortcutLabel(): string {
  return useSyncExternalStore(
    noSubscribe,
    () => shortcutLabel(),
    () => 'Ctrl K',
  );
}
