import type { Agent } from '@/data/agents';
import type { DemoSession } from './filter';
import styles from './picker.module.css';

interface Props {
  session: DemoSession | undefined;
  agent: Agent | undefined;
}

export function PickerPreview({ session, agent }: Readonly<Props>) {
  return (
    <section aria-label="Selected session" className={styles.preview}>
      {session && (
        <dl>
          <dt>Repo</dt>
          <dd>{session.repo}</dd>
          <dt>Worktree</dt>
          <dd>{session.worktree || '-'}</dd>
          <dt>Branch</dt>
          <dd>{session.branch}</dd>
          <dt>Agent</dt>
          <dd style={{ color: agent?.color }}>{session.agent}</dd>
          <dt>Resume</dt>
          <dd>{agent?.resume}</dd>
          <dt className={styles.wide}>Last prompt</dt>
          <dd className={styles.wide}>{session.last}</dd>
        </dl>
      )}
    </section>
  );
}
