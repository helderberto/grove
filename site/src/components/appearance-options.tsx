import type { Appearance } from '@/lib/appearance';
import { MonitorIcon, MoonIcon, SunIcon } from './icons';

export interface AppearanceOption {
  value: Appearance;
  label: string;
}

export const appearanceOptions: readonly AppearanceOption[] = [
  { value: 'system', label: 'System' },
  { value: 'light', label: 'Light' },
  { value: 'dark', label: 'Dark' },
];

interface AppearanceIconProps {
  value: Appearance;
  size?: number;
}

export function AppearanceIcon({ value, size }: Readonly<AppearanceIconProps>) {
  if (value === 'light') {
    return <SunIcon size={size} />;
  }
  if (value === 'dark') {
    return <MoonIcon size={size} />;
  }
  return <MonitorIcon size={size} />;
}
