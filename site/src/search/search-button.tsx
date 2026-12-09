import type { Ref } from 'react';
import { SearchIcon } from '@/components/icons';
import { shortcutLabel } from '@/lib/platform';
import styles from './search-button.module.css';

interface Props {
  onClick: () => void;
  ref?: Ref<HTMLButtonElement>;
}

export function SearchButton({ onClick, ref }: Readonly<Props>) {
  return (
    <button
      ref={ref}
      type="button"
      className={styles.button}
      aria-label="Search"
      aria-keyshortcuts="Control+K Meta+K"
      onClick={onClick}
    >
      <SearchIcon size={18} />
      <span className={styles.label}>Search</span>
      <kbd className={styles.kbd}>{shortcutLabel()}</kbd>
    </button>
  );
}
