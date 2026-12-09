import { useEffect, useState } from 'react';
import styles from './copy-command.module.css';

interface Props {
  command: string;
  resetAfterMs?: number;
  shell?: boolean;
  name?: string;
}

const State = { idle: 'Copy', copied: 'Copied', manual: 'Select and copy' } as const;
type State = (typeof State)[keyof typeof State];

export function CopyCommand({ command, resetAfterMs = 2000, shell = true, name }: Readonly<Props>) {
  const [label, setLabel] = useState<State>(State.idle);

  useEffect(() => {
    if (label !== State.copied) {
      return undefined;
    }
    const timer = setTimeout(() => setLabel(State.idle), resetAfterMs);
    return () => clearTimeout(timer);
  }, [label, resetAfterMs]);

  const copy = async () => {
    try {
      await navigator.clipboard.writeText(command);
      setLabel(State.copied);
    } catch {
      setLabel(State.manual);
    }
  };

  return (
    <div className={shell ? styles.copy : `${styles.copy} ${styles.text}`}>
      <code>
        {shell && <span className={styles.prompt}>$ </span>}
        {command}
      </code>
      <button type="button" aria-label={name && `Copy ${name}`} onClick={copy}>
        {label}
      </button>
      <span role="status" className={styles.hidden}>
        {label === State.idle ? '' : label}
      </span>
    </div>
  );
}
