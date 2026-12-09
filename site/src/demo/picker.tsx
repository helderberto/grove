import { useRef, useState, type KeyboardEvent } from 'react';
import { agentById } from '@/data/agents';
import { branch, themes } from '@/data/themes';
import { useAppearance } from '@/lib/appearance';
import styles from './picker.module.css';
import { filterSessions } from './filter';
import { PickerPreview } from './picker-preview';
import { PickerRow } from './picker-row';
import { demoSessions } from './sessions';
import { ThemeSelect } from './theme-select';
import { useThemeVars } from './use-theme-vars';

const latte = themes.find((t) => t.name === 'catppuccin-latte') ?? branch;

export function Picker() {
  const [query, setQuery] = useState('');
  const [selected, setSelected] = useState(0);
  const matches = filterSessions([...demoSessions], query);
  const cursor = Math.min(selected, Math.max(matches.length - 1, 0));
  const current = matches[cursor]?.session;
  const [chosen, setChosen] = useState<string | null>(null);
  const { scheme } = useAppearance();
  const fallback = scheme === 'light' ? latte : branch;
  const theme = themes.find((t) => t.name === chosen) ?? fallback;
  const rootRef = useRef<HTMLDivElement>(null);
  useThemeVars(rootRef, theme);

  const onKey = (e: KeyboardEvent<HTMLInputElement>) => {
    if (e.key === 'ArrowDown') {
      e.preventDefault();
      setSelected(Math.min(cursor + 1, matches.length - 1));
    }
    if (e.key === 'ArrowUp') {
      e.preventDefault();
      setSelected(Math.max(cursor - 1, 0));
    }
  };

  return (
    <div
      ref={rootRef}
      data-theme={theme.variant}
      role="group"
      aria-label="Picker demo"
      className={styles.picker}
    >
      <div className={styles.headRow}>
        <p className={styles.head}>
          grove · {demoSessions.length} live · 0 gone (hidden) · all agents
        </p>
        <ThemeSelect themes={themes} value={theme.name} onChange={setChosen} />
      </div>
      <div className={styles.prompt}>
        <label htmlFor="demo-query">&gt;</label>
        <input
          id="demo-query"
          aria-label="Filter sessions"
          aria-controls="demo-list"
          value={query}
          onChange={(e) => {
            setQuery(e.target.value);
            setSelected(0);
          }}
          onKeyDown={onKey}
          placeholder="type to filter, or try repo:api, age:<1d"
          autoComplete="off"
          spellCheck={false}
        />
        <span role="status" className={styles.count}>
          {matches.length}/{demoSessions.length}
        </span>
      </div>
      <div className={styles.body}>
        <ul id="demo-list" aria-label="Sessions" className={styles.list}>
          {matches.map((m, i) => (
            <PickerRow
              key={`${m.session.repo}-${m.session.first}`}
              match={m}
              selected={i === cursor}
              onPick={() => setSelected(i)}
            />
          ))}
          {matches.length === 0 && <li className={styles.empty}>no matches</li>}
        </ul>
        <PickerPreview session={current} agent={current ? agentById(current.agent) : undefined} />
      </div>
      <p className={styles.foot}>
        <kbd>⏎</kbd> resume · <kbd>↑↓</kbd> move · <kbd>ctrl+f</kbd> favorite · <kbd>ctrl+a</kbd>{' '}
        show gone · <kbd>?</kbd> help
      </p>
    </div>
  );
}
