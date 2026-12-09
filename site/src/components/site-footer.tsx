import { links } from '@/data/links';
import layout from '@/styles/layout.module.css';
import styles from './site-footer.module.css';

export function SiteFooter() {
  return (
    <footer className={styles.footer}>
      <div className={`${layout.wrap} ${styles.row}`}>
        <span>grove is MIT licensed. A grove is a small group of trees growing together.</span>
        <span>
          <a href="/llms.txt">llms.txt</a> · <a href={links.contributing}>Contribute</a> ·{' '}
          <a href={links.releases}>Releases</a>
        </span>
      </div>
    </footer>
  );
}
