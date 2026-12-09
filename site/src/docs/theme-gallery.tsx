import type { ThemeInfo } from '@/data/themes';
import styles from './docs.module.css';

interface Props {
  themes: readonly ThemeInfo[];
}

export function ThemeGallery({ themes }: Readonly<Props>) {
  return (
    <ul className={styles.gallery}>
      {themes.map(({ name, source, colors }) => (
        <li key={name}>
          <svg className={styles.swatch} viewBox="0 0 4 1" aria-hidden="true">
            {[colors.bg, colors.text, colors.accent, colors.match].map((fill, i) => (
              <rect key={`${String(i)}-${fill}`} x={i} width="1" height="1" fill={fill} />
            ))}
          </svg>
          <a href={source}>{name}</a>
        </li>
      ))}
    </ul>
  );
}
