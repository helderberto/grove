import type { ThemeInfo, ThemeVariant } from '@/data/themes';
import styles from './docs.module.css';

interface Props {
  themes: readonly ThemeInfo[];
}

const groups: readonly { variant: ThemeVariant; title: string }[] = [
  { variant: 'dark', title: 'Dark' },
  { variant: 'light', title: 'Light' },
];

export function ThemeGallery({ themes }: Readonly<Props>) {
  return (
    <>
      {groups.map(({ variant, title }) => {
        const group = themes.filter((t) => t.variant === variant);
        if (group.length === 0) {
          return null;
        }
        return (
          <section key={variant}>
            <h3>{title}</h3>
            <ul className={styles.gallery} aria-label={`${title} themes`}>
              {group.map(({ name, source, colors }) => (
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
          </section>
        );
      })}
    </>
  );
}
