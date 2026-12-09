import layout from '@/styles/layout.module.css';
import styles from './landing.module.css';

const facts = [
  'Reads the session files already on your disk',
  'Makes no network calls and sends nothing anywhere',
  'Needs no account and no API key',
  'Opens no port, so nothing is exposed on the internet',
] as const;

export function LocalFirst() {
  return (
    <section id="local-first" aria-labelledby="local-first-h" className={layout.band}>
      <div className={`${layout.wrap} ${styles.section} ${styles.split}`}>
        <div>
          <h2 id="local-first-h">Your sessions never leave your machine.</h2>
          <p>
            grove is a program that reads files. Your conversations stay where your agents wrote
            them, and nothing is uploaded, synced or shared.
          </p>
        </div>
        <ul className={styles.facts}>
          {facts.map((f) => (
            <li key={f}>{f}</li>
          ))}
        </ul>
      </div>
    </section>
  );
}
