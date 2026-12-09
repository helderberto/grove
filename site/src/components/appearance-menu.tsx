import { useCallback, useEffect, useRef, useState, type KeyboardEvent } from 'react';
import { useAppearance } from '@/lib/appearance';
import { useDismiss } from '@/lib/use-dismiss';
import { AppearanceIcon, appearanceOptions } from './appearance-options';
import styles from './appearance-menu.module.css';
import { CheckIcon } from './icons';

export function AppearanceMenu() {
  const { appearance, setAppearance } = useAppearance();
  const [open, setOpen] = useState(false);
  const rootRef = useRef<HTMLDivElement>(null);
  const buttonRef = useRef<HTMLButtonElement>(null);
  const menuRef = useRef<HTMLDivElement>(null);
  const current = appearanceOptions.find((o) => o.value === appearance);

  const close = useCallback(() => {
    setOpen(false);
    buttonRef.current?.focus();
  }, []);
  useDismiss({ ref: rootRef, active: open, onDismiss: close });

  useEffect(() => {
    if (open) {
      menuRef.current?.querySelector<HTMLElement>('[aria-checked="true"]')?.focus();
    }
  }, [open]);

  const onMenuKey = (e: KeyboardEvent<HTMLDivElement>) => {
    const items = [
      ...(menuRef.current?.querySelectorAll<HTMLElement>('[role="menuitemradio"]') ?? []),
    ];
    const at = items.findIndex((item) => item === document.activeElement);
    const moves: Record<string, number> = {
      ArrowDown: (at + 1) % items.length,
      ArrowUp: (at - 1 + items.length) % items.length,
      Home: 0,
      End: items.length - 1,
    };
    const target = moves[e.key];
    if (target !== undefined) {
      e.preventDefault();
      items[target]?.focus();
    }
    if (e.key === 'Tab') {
      setOpen(false);
    }
  };

  return (
    <div ref={rootRef} className={styles.root}>
      <button
        ref={buttonRef}
        type="button"
        className={styles.button}
        aria-label={`Appearance: ${current?.label}`}
        aria-haspopup="menu"
        aria-expanded={open}
        onClick={() => setOpen(!open)}
      >
        <AppearanceIcon value={appearance} />
      </button>
      {open && (
        <div
          ref={menuRef}
          role="menu"
          aria-label="Appearance"
          className={styles.menu}
          tabIndex={-1}
          onKeyDown={onMenuKey}
        >
          {appearanceOptions.map((o) => (
            <button
              key={o.value}
              type="button"
              role="menuitemradio"
              aria-checked={o.value === appearance}
              tabIndex={-1}
              className={styles.item}
              onClick={() => {
                setAppearance(o.value);
                close();
              }}
            >
              <AppearanceIcon value={o.value} size={18} />
              {o.label}
              {o.value === appearance && <CheckIcon size={16} />}
            </button>
          ))}
        </div>
      )}
    </div>
  );
}
