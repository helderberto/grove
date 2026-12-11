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
  compact?: boolean;
}

const titleLine = 24;
const subLine = 20;
const boxClass = {
  plain: styles.box,
  accent: `${styles.box} ${styles.boxAccent}`,
  dashed: `${styles.box} ${styles.boxDashed}`,
} as const;

export function Box({
  x,
  y,
  width,
  height,
  title,
  lines,
  tone = 'plain',
  compact = false,
}: Readonly<BoxProps>) {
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
        className={compact ? `${styles.title} ${styles.titleSmall}` : styles.title}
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

interface ArrowHeadsProps {
  prefix: string;
}

export function ArrowHeads({ prefix }: Readonly<ArrowHeadsProps>) {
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
  anchor?: 'start' | 'middle';
  rotate?: boolean;
}

export function Label({
  x,
  y,
  text,
  accent = false,
  anchor = 'middle',
  rotate = false,
}: Readonly<LabelProps>) {
  return (
    <text
      x={x}
      y={y}
      textAnchor={anchor}
      dominantBaseline="central"
      transform={rotate ? `rotate(-90 ${x} ${y})` : undefined}
      className={accent ? `${styles.label} ${styles.labelAccent}` : styles.label}
    >
      {text}
    </text>
  );
}

interface DrawingProps {
  label: string;
  viewBox: string;
  variant: 'wide' | 'stacked';
  children: React.ReactNode;
}

export function Drawing({ label, viewBox, variant, children }: Readonly<DrawingProps>) {
  return (
    <svg
      role="img"
      aria-label={label}
      viewBox={viewBox}
      className={`${styles.svg} ${variant === 'wide' ? styles.wide : styles.stacked}`}
    >
      {children}
    </svg>
  );
}

interface FigureProps {
  caption: string;
  children: React.ReactNode;
}

export function Figure({ caption, children }: Readonly<FigureProps>) {
  return (
    <figure className={styles.figure}>
      {children}
      <figcaption className={styles.caption}>{caption}</figcaption>
    </figure>
  );
}
