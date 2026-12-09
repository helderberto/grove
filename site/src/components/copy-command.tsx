import { useEffect, useState } from 'react';
import styles from './copy-command.module.css';

interface Props {
  command: string;
}

const State = { idle: 'Copy', copied: 'Copied', manual: 'Select and copy' } as const;
type State = (typeof State)[keyof typeof State];

const resetAfterMs = 2000;

export function CopyCommand({ command }: Readonly<Props>) {
  const [label, setLabel] = useState<State>(State.idle);

  useEffect(() => {
    if (label !== State.copied) {
      return undefined;
    }
    const timer = setTimeout(() => setLabel(State.idle), resetAfterMs);
    return () => clearTimeout(timer);
  }, [label]);

  const copy = async () => {
    try {
      await navigator.clipboard.writeText(command);
      setLabel(State.copied);
    } catch {
      setLabel(State.manual);
    }
  };

  return (
    <div className={styles.copy}>
      <code>
        <span className={styles.prompt}>$ </span>
        {command}
      </code>
      <button type="button" onClick={copy}>
        {label}
      </button>
      <span role="status" className={styles.hidden}>
        {label === State.idle ? '' : label}
      </span>
    </div>
  );
}
