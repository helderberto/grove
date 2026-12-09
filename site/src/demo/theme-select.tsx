import type { ThemeInfo, ThemeVariant } from '@/data/themes';
import styles from './picker.module.css';

interface Props {
  themes: readonly ThemeInfo[];
  value: string;
  onChange: (name: string) => void;
}

const groups: readonly { variant: ThemeVariant; label: string }[] = [
  { variant: 'dark', label: 'Dark' },
  { variant: 'light', label: 'Light' },
];

export function ThemeSelect({ themes, value, onChange }: Readonly<Props>) {
  return (
    <label className={styles.theme}>
      Theme
      <select value={value} onChange={(e) => onChange(e.target.value)}>
        {groups.map(({ variant, label }) => (
          <optgroup key={variant} label={label}>
            {themes
              .filter((t) => t.variant === variant)
              .map((t) => (
                <option key={t.name} value={t.name}>
                  {t.name}
                </option>
              ))}
          </optgroup>
        ))}
      </select>
    </label>
  );
}
