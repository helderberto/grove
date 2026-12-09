import { agents } from '@/data/agents';
import styles from './agents-table.module.css';

export function AgentsTable() {
  return (
    <div className={styles.box}>
      <table className={styles.table}>
        <thead>
          <tr>
            <th scope="col">Agent</th>
            <th scope="col">Sessions read from</th>
            <th scope="col">Resumed with</th>
          </tr>
        </thead>
        <tbody>
          {agents.map((a) => (
            <tr key={a.id}>
              <th scope="row">
                <span className={styles.dot} style={{ background: a.color }} aria-hidden="true" />
                {a.name}
              </th>
              <td className={`${styles.code} ${styles.path}`}>{a.sessions}</td>
              <td className={`${styles.code} ${styles.resume}`}>{a.resume}</td>
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  );
}
