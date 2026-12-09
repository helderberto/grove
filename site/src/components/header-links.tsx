import { links } from '@/data/links';
import { GitHubIcon } from './icons';
import styles from './site-header.module.css';

interface Props {
  docs: boolean;
  onNavigate?: () => void;
}

export function NavLinks({ docs, onNavigate }: Readonly<Props>) {
  return (
    <>
      <a href="/docs/" aria-current={docs ? 'page' : undefined} onClick={onNavigate}>
        Docs
      </a>
      <a href="/#how" onClick={onNavigate}>
        How it works
      </a>
      <a href="/#agents" onClick={onNavigate}>
        Agents
      </a>
      <a href={links.changelog}>Changelog</a>
    </>
  );
}

export function GitHubLink({ labelled }: Readonly<{ labelled?: boolean }>) {
  return (
    <a
      href={links.repo}
      className={labelled ? styles.githubRow : styles.github}
      aria-label={labelled ? undefined : 'grove on GitHub'}
    >
      <GitHubIcon />
      {labelled && 'grove on GitHub'}
    </a>
  );
}
