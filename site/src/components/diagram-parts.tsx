import styles from './diagram.module.css';

export type Tone = 'plain' | 'accent' | 'dashed';

interface BoxProps {
  x: number;
  y: number;
  width: number;
  height: number;
  title: string;
  lines: readonly string[];
  tone?: Tone;
}

const titleLine = 24;
const subLine = 20;
const boxClass = {
  plain: styles.box,
  accent: `${styles.box} ${styles.boxAccent}`,
  dashed: `${styles.box} ${styles.boxDashed}`,
} as const;

export function Box({ x, y, width, height, title, lines, tone = 'plain' }: Readonly<BoxProps>) {
  const top = y + (height - titleLine - subLine * lines.length) / 2;
  const cx = x + width / 2;
  return (
    <g>
      <rect x={x} y={y} width={width} height={height} rx={10} className={boxClass[tone]} />
      <text
        x={cx}
        y={top + titleLine / 2}
        textAnchor="middle"
        dominantBaseline="central"
        className={styles.title}
      >
        {title}
      </text>
      {lines.map((line, i) => (
        <text
          key={line}
          x={cx}
          y={top + titleLine + subLine * i + subLine / 2}
          textAnchor="middle"
          dominantBaseline="central"
          className={styles.sub}
        >
          {line}
        </text>
      ))}
    </g>
  );
}

export const headId = (prefix: string, tone: 'plain' | 'accent') => `${prefix}-head-${tone}`;

export function ArrowHeads({ prefix }: Readonly<{ prefix: string }>) {
  return (
    <defs>
      <marker
        id={headId(prefix, 'plain')}
        orient="auto"
        markerWidth={5}
        markerHeight={5}
        refX={2}
        refY={2}
        overflow="visible"
      >
        <path d="M0 0 L4 2 L0 4 Z" className={styles.head} />
      </marker>
      <marker
        id={headId(prefix, 'accent')}
        orient="auto"
        markerWidth={5}
        markerHeight={5}
        refX={2}
        refY={2}
        overflow="visible"
      >
        <path d="M0 0 L4 2 L0 4 Z" className={styles.headAccent} />
      </marker>
    </defs>
  );
}

interface ArrowProps {
  prefix: string;
  d: string;
  tone?: 'plain' | 'accent';
  dashed?: boolean;
  head?: boolean;
}

export function Arrow({
  prefix,
  d,
  tone = 'plain',
  dashed = false,
  head = true,
}: Readonly<ArrowProps>) {
  const cls = [styles.arrow, tone === 'accent' && styles.arrowAccent, dashed && styles.arrowDashed]
    .filter(Boolean)
    .join(' ');
  return (
    <path d={d} className={cls} markerEnd={head ? `url(#${headId(prefix, tone)})` : undefined} />
  );
}

interface LabelProps {
  x: number;
  y: number;
  text: string;
  accent?: boolean;
}

export function Label({ x, y, text, accent = false }: Readonly<LabelProps>) {
  return (
    <text
      x={x}
      y={y}
      textAnchor="middle"
      dominantBaseline="central"
      className={accent ? `${styles.label} ${styles.labelAccent}` : styles.label}
    >
      {text}
    </text>
  );
}

export function Figure({
  label,
  caption,
  viewBox,
  children,
}: Readonly<{ label: string; caption: string; viewBox: string; children: React.ReactNode }>) {
  return (
    <figure className={styles.figure}>
      <div
        className={styles.scroll}
        role="region"
        aria-label="Diagram, scrolls sideways on small screens"
        // eslint-disable-next-line jsx-a11y-x/no-noninteractive-tabindex -- keyboard users must scroll the wide drawing
        tabIndex={0}
      >
        <svg role="img" aria-label={label} viewBox={viewBox} className={styles.svg}>
          {children}
        </svg>
      </div>
      <figcaption className={styles.caption}>{caption}</figcaption>
    </figure>
  );
}
