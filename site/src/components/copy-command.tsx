import { useState } from 'react';
import styles from './copy-command.module.css';

interface Props {
  command: string;
}

export function CopyCommand({ command }: Readonly<Props>) {
  const [copied, setCopied] = useState(false);
  const copy = async () => {
    await navigator.clipboard.writeText(command);
    setCopied(true);
  };
  return (
    <div className={styles.copy}>
      <code>
        <span className={styles.prompt}>$ </span>
        {command}
      </code>
      <button type="button" onClick={copy}>
        {copied ? 'Copied' : 'Copy'}
      </button>
    </div>
  );
}
