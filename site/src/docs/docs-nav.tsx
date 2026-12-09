import { useSyncExternalStore } from 'react';
import { useMediaQuery } from '@/lib/use-media-query';
import styles from './docs.module.css';
import { nav } from './nav';

const subscribe = (onChange: () => void) => {
  window.addEventListener('hashchange', onChange);
  return () => window.removeEventListener('hashchange', onChange);
};
const currentHash = () => location.hash.slice(1);

export function DocsNav() {
  const active = useSyncExternalStore(subscribe, currentHash, () => '');
  const wide = useMediaQuery('(min-width: 48rem)', false);
  return (
    <nav aria-label="Documentation" className={styles.nav}>
      <details open={wide} className={styles.toc}>
        <summary>On this page</summary>
        {nav.map((g) => (
          <div key={g.title}>
            <p className={styles.group}>{g.title}</p>
            <ul className={styles.graph}>
              {g.items.map(([id, title]) => (
                <li key={id}>
                  <a href={`#${id}`} aria-current={active === id ? 'location' : undefined}>
                    {title}
                  </a>
                </li>
              ))}
            </ul>
          </div>
        ))}
      </details>
    </nav>
  );
}
