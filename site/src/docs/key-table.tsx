import type { Row } from '@/data/reference';
import styles from './docs.module.css';

interface Props {
  head: Row;
  rows: readonly Row[];
}

export function KeyTable({ head, rows }: Readonly<Props>) {
  return (
    <div className={styles.box}>
      <table>
        <thead>
          <tr>
            <th scope="col">{head[0]}</th>
            <th scope="col">{head[1]}</th>
          </tr>
        </thead>
        <tbody>
          {rows.map(([k, v]) => (
            <tr key={k}>
              <td>{k}</td>
              <td>{v}</td>
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  );
}
