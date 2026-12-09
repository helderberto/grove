import { links } from '@/data/links';
import layout from '@/styles/layout.module.css';
import { Logo } from './logo';
import styles from './site-header.module.css';

interface Props {
  section?: string;
}

export function SiteHeader({ section }: Readonly<Props>) {
  return (
    <header className={styles.header}>
      <nav aria-label="Main" className={`${layout.wrap} ${styles.nav}`}>
        <a href="/" className={styles.brand}>
          <Logo />
          grove
          {section && <small>{section}</small>}
        </a>
        <div className={styles.links}>
          <a href="/#how">How it works</a>
          <a href="/#agents">Agents</a>
          <a href="/docs/">Docs</a>
          <a href={links.changelog}>Changelog</a>
          <a href={links.repo} className={styles.button}>
            GitHub
          </a>
        </div>
      </nav>
    </header>
  );
}
