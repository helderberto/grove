import type { Match } from './filter';
import styles from './picker.module.css';

interface Props {
  match: Match;
  selected: boolean;
  onPick: () => void;
}

export function PickerRow({ match, selected, onPick }: Readonly<Props>) {
  const { session, match: hl } = match;
  const label = session.worktree ? `${session.repo}/${session.worktree}` : session.repo;
  return (
    <li>
      <button type="button" aria-pressed={selected} className={styles.row} onClick={onPick}>
        <span className={styles.marker} aria-hidden="true">
          {selected ? '▌' : ''}
        </span>
        <span className={styles.status} aria-hidden="true">
          {session.favorite ? '★' : '●'}
        </span>
        <span>{label}</span>
        <span className={styles.text}>
          {hl.pre}
          {hl.hit && <mark>{hl.hit}</mark>}
          {hl.post}
        </span>
        <span className={styles.age}>{session.age}</span>
      </button>
    </li>
  );
}
