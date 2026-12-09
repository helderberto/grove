import { SiteFooter } from '@/components/site-footer';
import { SiteHeader } from '@/components/site-header';
import { version } from '@/data/version';
import layout from '@/styles/layout.module.css';
import { DocsNav } from './docs-nav';
import styles from './docs.module.css';
import { SectionsCustomize } from './sections-customize';
import { SectionsMcp } from './sections-mcp';
import { SectionsInternals } from './sections-internals';
import { SectionsLocalFirst } from './sections-local-first';
import { SectionsReference } from './sections-reference';
import { SectionsStart } from './sections-start';

export function DocsPage() {
  return (
    <>
      <SiteHeader section={`docs · v${version}`} />
      <div className={`${layout.wrap} ${styles.layout}`}>
        <DocsNav />
        <main className={styles.doc}>
          <SectionsStart />
          <SectionsLocalFirst />
          <SectionsReference />
          <SectionsMcp />
          <SectionsCustomize />
          <SectionsInternals />
        </main>
      </div>
      <SiteFooter />
    </>
  );
}
