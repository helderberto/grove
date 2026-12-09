import { useEffect, useState } from 'react';
import styles from './copy-command.module.css';
import { CheckIcon, CopyIcon } from './icons';

interface Props {
  command: string;
  resetAfterMs?: number;
  shell?: boolean;
  name?: string;
}

type Status = 'idle' | 'copied' | 'manual';

const tips: Readonly<Record<Status, string>> = {
  idle: '',
  copied: 'Copied',
  manual: 'Select and copy',
};

export function CopyCommand({ command, resetAfterMs = 2000, shell = true, name }: Readonly<Props>) {
  const [status, setStatus] = useState<Status>('idle');

  useEffect(() => {
    if (status !== 'copied') {
      return undefined;
    }
    const timer = setTimeout(() => setStatus('idle'), resetAfterMs);
    return () => clearTimeout(timer);
  }, [status, resetAfterMs]);

  const copy = async () => {
    try {
      await navigator.clipboard.writeText(command);
      setStatus('copied');
    } catch {
      setStatus('manual');
    }
  };

  const idleName = name ? `Copy ${name}` : 'Copy';

  return (
    <div className={shell ? styles.copy : `${styles.copy} ${styles.text}`}>
      <code>
        {shell && <span className={styles.prompt}>$ </span>}
        {command}
      </code>
      <button
        type="button"
        className={styles.button}
        data-state={status}
        aria-label={tips[status] || idleName}
        onClick={copy}
      >
        <span className={styles.icons} aria-hidden="true">
          <CopyIcon size={18} />
          <CheckIcon size={18} />
        </span>
        <span className={styles.tip} aria-hidden="true">
          {tips[status]}
        </span>
      </button>
      <span role="status" className={styles.hidden}>
        {tips[status]}
      </span>
    </div>
  );
}
