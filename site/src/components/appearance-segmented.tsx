import { useAppearance } from '@/lib/appearance';
import { AppearanceIcon, appearanceOptions } from './appearance-options';
import styles from './appearance-segmented.module.css';

export function AppearanceSegmented() {
  const { appearance, setAppearance } = useAppearance();
  return (
    <div role="radiogroup" aria-label="Appearance" className={styles.group}>
      {appearanceOptions.map((o) => (
        <label key={o.value} className={styles.option}>
          <input
            type="radio"
            name="appearance"
            value={o.value}
            checked={o.value === appearance}
            onChange={() => setAppearance(o.value)}
          />
          <AppearanceIcon value={o.value} size={18} />
          {o.label}
        </label>
      ))}
    </div>
  );
}
