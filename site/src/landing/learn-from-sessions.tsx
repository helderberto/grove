import { CopyCommand } from '@/components/copy-command';
import { LearningDiagram } from '@/components/learning-diagram';
import { learnPrompts } from '@/data/learn-prompts';
import layout from '@/styles/layout.module.css';
import styles from './landing.module.css';

export function LearnFromSessions() {
  return (
    <section id="learn" aria-labelledby="learn-h" className={`${layout.band} ${layout.raised}`}>
      <div className={`${layout.wrap} ${styles.section}`}>
        <h2 id="learn-h">Let your AI app learn from your sessions.</h2>
        <p>
          <code>grove mcp</code> lets Claude Code, Claude Desktop or Cursor search and read your
          past sessions. It can spot what you keep correcting and propose lines for your{' '}
          <code>AGENTS.md</code>. You review every change.
        </p>
        <LearningDiagram />
        <ul aria-label="Example prompts" className={styles.prompts}>
          {learnPrompts.slice(0, 4).map(({ title, prompt }) => (
            <li key={title}>
              <h3>{title}</h3>
              <CopyCommand command={prompt} shell={false} name={title} />
            </li>
          ))}
        </ul>
        <p>
          <a href="/docs/#learn">See how to learn from your sessions</a>
        </p>
      </div>
    </section>
  );
}
