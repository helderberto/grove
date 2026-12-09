import { SiteFooter } from '@/components/site-footer';
import { SiteHeader } from '@/components/site-header';
import layout from '@/styles/layout.module.css';
import { DocsNav } from './docs-nav';
import styles from './docs.module.css';
import { SectionsCustomize } from './sections-customize';
import { SectionsInternals } from './sections-internals';
import { SectionsReference } from './sections-reference';
import { SectionsStart } from './sections-start';

export function DocsPage() {
  return (
    <>
      <SiteHeader section="docs · v0.2.0" />
      <div className={`${layout.wrap} ${styles.layout}`}>
        <DocsNav />
        <main className={styles.doc}>
          <SectionsStart />
          <SectionsReference />
          <SectionsCustomize />
          <SectionsInternals />
        </main>
      </div>
      <SiteFooter />
    </>
  );
}
