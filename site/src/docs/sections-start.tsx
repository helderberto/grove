import { links } from '@/data/links';
import { version } from '@/data/version';
import styles from './docs.module.css';

export function SectionsStart() {
  return (
    <>
      <h1 id="overview">grove documentation</h1>
      <p className={styles.lede}>
        grove finds the sessions of your AI coding agents across every repo and git worktree, and
        resumes the one you pick in its own directory. This page covers every command, flag, key and
        setting in v{version}.
      </p>

      <h2 id="install">Install</h2>
      <pre>
        <span className={styles.comment}># Homebrew, macOS and Linux</span>
        {'\n'}
        <code>brew install helderberto/tap/grove</code>
        {'\n\n'}
        <span className={styles.comment}># Update to the latest release</span>
        {'\n'}
        <code>brew update &amp;&amp; brew upgrade grove</code>
        {'\n\n'}
        <span className={styles.comment}># Go 1.27 or newer</span>
        {'\n'}
        <code>go install github.com/helderberto/grove@latest</code>
        {'\n\n'}
        <span className={styles.comment}># From source</span>
        {'\n'}
        <code>
          git clone https://github.com/helderberto/grove.git &amp;&amp; cd grove &amp;&amp; make
          install
        </code>
      </pre>
      <p>
        Prebuilt archives for darwin and linux, amd64 and arm64, are on each{' '}
        <a href={links.releases}>GitHub release</a>. Check the install with{' '}
        <code>grove --version</code>.
      </p>

      <h2 id="quick-start">Quick start</h2>
      <pre>
        {'grove          '}
        <span className={styles.comment}># every session, every agent, newest first</span>
        {'\ngrove --here   '}
        <span className={styles.comment}># only the repo you are in, worktrees included</span>
        {'\ngrove dash     '}
        <span className={styles.comment}>
          # trees on the left, sessions and git status on the right
        </span>
      </pre>
      <p>
        Type to filter, move with <code>↑</code> <code>↓</code>, press <code>Enter</code>. grove
        changes to the session’s directory and replaces itself with the agent’s resume command.
      </p>
    </>
  );
}
