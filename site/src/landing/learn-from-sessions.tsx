import { LearningDiagram } from '@/components/learning-diagram';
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
        <p>
          <a href="/docs/#learn">See how to learn from your sessions</a>
        </p>
      </div>
    </section>
  );
}
