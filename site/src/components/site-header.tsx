import { useCallback, useRef, useState } from 'react';
import { useMediaQuery } from '@/lib/use-media-query';
import { useDismiss } from '@/lib/use-dismiss';
import { useScrolled } from '@/lib/use-scrolled';
import { SearchButton } from '@/search/search-button';
import { SearchDialog } from '@/search/search-dialog';
import { useSearchShortcut } from '@/search/use-search-shortcut';
import layout from '@/styles/layout.module.css';
import { AppearanceMenu } from './appearance-menu';
import { GitHubLink, NavLinks } from './header-links';
import { Logo } from './logo';
import { MobileMenu } from './mobile-menu';
import styles from './site-header.module.css';

interface Props {
  section?: string;
}

export function SiteHeader({ section }: Readonly<Props>) {
  const wide = useMediaQuery('(min-width: 48rem)');
  const scrolled = useScrolled();
  const [menu, setMenu] = useState(false);
  const [searching, setSearching] = useState(false);
  const headerRef = useRef<HTMLElement>(null);
  const menuButtonRef = useRef<HTMLButtonElement>(null);
  const searchButtonRef = useRef<HTMLButtonElement>(null);
  const menuOpen = menu && !wide;

  const closeMenu = useCallback(() => {
    setMenu(false);
    menuButtonRef.current?.focus();
  }, []);
  const openSearch = useCallback(() => {
    setMenu(false);
    setSearching(true);
  }, []);
  const closeSearch = useCallback(() => {
    setSearching(false);
    searchButtonRef.current?.focus();
  }, []);

  useDismiss({ ref: headerRef, active: menuOpen, onDismiss: closeMenu });
  useSearchShortcut(openSearch);

  return (
    <header ref={headerRef} className={styles.header} data-scrolled={scrolled || undefined}>
      <div className={`${layout.wrap} ${styles.bar}`}>
        <a href="/" className={styles.brand}>
          <Logo />
          grove
          {section && <small>{section}</small>}
        </a>
        {wide && (
          <nav aria-label="Main" className={styles.links}>
            <NavLinks docs={Boolean(section)} />
          </nav>
        )}
        <div className={styles.cluster}>
          <SearchButton ref={searchButtonRef} onClick={openSearch} />
          {wide ? (
            <>
              <AppearanceMenu />
              <GitHubLink />
            </>
          ) : (
            <MobileMenu
              open={menuOpen}
              docs={Boolean(section)}
              onToggle={() => setMenu(!menu)}
              onClose={closeMenu}
              buttonRef={menuButtonRef}
            />
          )}
        </div>
      </div>
      {searching && <SearchDialog onClose={closeSearch} />}
    </header>
  );
}
