import { useEffect, useRef, type Ref } from 'react';
import { useScrollLock } from '@/lib/use-scroll-lock';
import { AppearanceSegmented } from './appearance-segmented';
import { GitHubLink, NavLinks } from './header-links';
import { CloseIcon, MenuIcon } from './icons';
import styles from './site-header.module.css';

interface Props {
  open: boolean;
  docs: boolean;
  onToggle: () => void;
  onClose: () => void;
  buttonRef: Ref<HTMLButtonElement>;
}

export function MobileMenu({ open, docs, onToggle, onClose, buttonRef }: Readonly<Props>) {
  const navRef = useRef<HTMLElement>(null);
  useScrollLock(open);

  useEffect(() => {
    if (open) {
      navRef.current?.querySelector('a')?.focus();
    }
  }, [open]);

  return (
    <>
      <button
        ref={buttonRef}
        type="button"
        className={styles.iconButton}
        aria-label="Menu"
        aria-expanded={open}
        aria-controls="mobile-menu"
        onClick={onToggle}
      >
        {open ? <CloseIcon /> : <MenuIcon />}
      </button>
      {open && (
        <div id="mobile-menu" className={styles.sheet}>
          <button
            type="button"
            tabIndex={-1}
            aria-label="Close menu"
            className={styles.backdrop}
            onClick={onClose}
          />
          <div className={styles.panel}>
            <nav ref={navRef} aria-label="Main" className={styles.stack}>
              <NavLinks docs={docs} onNavigate={onClose} />
            </nav>
            <div className={styles.setting}>
              <p id="appearance-label">Appearance</p>
              <AppearanceSegmented />
            </div>
            <GitHubLink labelled />
          </div>
        </div>
      )}
    </>
  );
}
