import { useEffect, useMemo, useRef, useState, type KeyboardEvent } from 'react';
import { SearchIcon } from '@/components/icons';
import { useDismiss } from '@/lib/use-dismiss';
import { useScrollLock } from '@/lib/use-scroll-lock';
import { Highlight } from './highlight';
import { navigate } from './navigate';
import { search } from './search';
import styles from './search-dialog.module.css';

interface Props {
  onClose: () => void;
}

const optionId = (i: number) => `search-option-${i}`;

function status(count: number, query: string): string {
  if (count === 0) {
    return 'No results';
  }
  const noun = count === 1 ? 'result' : 'results';
  return query.trim() ? `${count} ${noun}` : `${count} suggested ${noun}`;
}

export function SearchDialog({ onClose }: Readonly<Props>) {
  const [query, setQuery] = useState('');
  const [active, setActive] = useState(0);
  const dialogRef = useRef<HTMLDivElement>(null);
  const inputRef = useRef<HTMLInputElement>(null);
  const listRef = useRef<HTMLUListElement>(null);
  const results = useMemo(() => search(query), [query]);
  const cursor = Math.min(active, results.length - 1);

  useScrollLock(true);
  useDismiss({ ref: dialogRef, active: true, onDismiss: onClose });

  useEffect(() => {
    inputRef.current?.focus();
  }, []);

  useEffect(() => {
    const list = listRef.current;
    const option = list?.children[cursor];
    if (!list || !(option instanceof HTMLElement)) {
      return;
    }
    if (option.offsetTop < list.scrollTop) {
      list.scrollTop = option.offsetTop;
    } else if (option.offsetTop + option.offsetHeight > list.scrollTop + list.clientHeight) {
      list.scrollTop = option.offsetTop + option.offsetHeight - list.clientHeight;
    }
  }, [cursor]);

  const go = (i: number) => {
    const entry = results[i];
    if (entry) {
      onClose();
      navigate(entry.href);
    }
  };

  const onKey = (e: KeyboardEvent<HTMLInputElement>) => {
    const last = results.length - 1;
    if (e.key === 'ArrowDown') {
      e.preventDefault();
      setActive(cursor >= last ? 0 : cursor + 1);
    } else if (e.key === 'ArrowUp') {
      e.preventDefault();
      setActive(cursor <= 0 ? Math.max(last, 0) : cursor - 1);
    } else if (e.key === 'Enter') {
      e.preventDefault();
      go(cursor);
    } else if (e.key === 'Tab') {
      e.preventDefault();
    }
  };

  return (
    <div className={styles.overlay}>
      <div
        ref={dialogRef}
        role="dialog"
        aria-modal="true"
        aria-label="Search"
        className={styles.dialog}
      >
        <div className={styles.bar}>
          <SearchIcon />
          <input
            ref={inputRef}
            type="text"
            role="combobox"
            aria-label="Search grove"
            aria-expanded="true"
            aria-controls="search-results"
            aria-autocomplete="list"
            aria-activedescendant={cursor >= 0 ? optionId(cursor) : undefined}
            className={styles.input}
            value={query}
            placeholder="Search commands, flags, keys, themes"
            autoComplete="off"
            spellCheck={false}
            onChange={(e) => {
              setQuery(e.target.value);
              setActive(0);
            }}
            onKeyDown={onKey}
          />
          <kbd>esc</kbd>
        </div>
        <ul
          ref={listRef}
          id="search-results"
          role="listbox"
          aria-label="Results"
          className={styles.list}
        >
          {results.map((entry, i) => (
            <li
              key={entry.id}
              id={optionId(i)}
              role="option"
              aria-selected={i === cursor}
              className={styles.option}
              onMouseMove={() => setActive(i)}
              onPointerUp={(e) => e.button === 0 && go(i)}
            >
              <span className={styles.title}>
                <Highlight text={entry.title} query={query} />
              </span>
              <span className={styles.crumb}>
                {entry.page === 'docs' ? 'Docs' : 'Home'} · {entry.section}
              </span>
              {entry.text && (
                <span className={styles.text}>
                  <Highlight text={entry.text} query={query} />
                </span>
              )}
            </li>
          ))}
        </ul>
        {results.length === 0 && <p className={styles.empty}>Nothing matches “{query.trim()}”.</p>}
        <p role="status" className={styles.sr}>
          {status(results.length, query)}
        </p>
        <p className={styles.hints} aria-hidden="true">
          <span>
            <kbd>↑</kbd> <kbd>↓</kbd> move
          </span>
          <span>
            <kbd>↵</kbd> open
          </span>
          <span>
            <kbd>esc</kbd> close
          </span>
        </p>
      </div>
    </div>
  );
}
