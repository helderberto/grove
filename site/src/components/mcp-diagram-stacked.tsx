import styles from './diagram.module.css';
import { Arrow, ArrowHeads, Box, Drawing, Label } from './diagram-parts';

interface McpStackedProps {
  label: string;
}

export function McpStacked({ label }: Readonly<McpStackedProps>) {
  return (
    <Drawing label={label} viewBox="0 0 352 624" variant="stacked">
      <ArrowHeads prefix="mcps" />
      <rect x={8} y={8} width={336} height={464} rx={16} className={styles.boundary} />
      <text
        x={24}
        y={28}
        dominantBaseline="central"
        className={`${styles.label} ${styles.eyebrow}`}
      >
        YOUR MACHINE
      </text>
      <Box
        x={36}
        y={48}
        width={280}
        height={96}
        title="Session files"
        lines={['~/.claude · ~/.codex', '~/.gemini']}
      />
      <Box
        x={36}
        y={200}
        width={280}
        height={96}
        title="grove mcp"
        lines={['read-only · stdio']}
        tone="accent"
      />
      <Box
        x={36}
        y={360}
        width={280}
        height={96}
        title="Your AI app"
        lines={['Claude Code · Desktop', 'Cursor']}
      />
      <Box
        x={36}
        y={520}
        width={280}
        height={96}
        title="Its model"
        lines={['outside grove']}
        tone="dashed"
      />
      <Arrow prefix="mcps" d="M176 144 L176 195" />
      <Arrow prefix="mcps" d="M64 360 L64 301" />
      <Arrow prefix="mcps" d="M150 296 L150 355" tone="accent" />
      <Arrow prefix="mcps" d="M176 456 L176 515" dashed />
      <Label x={186} y={170} text="reads" anchor="start" />
      <Label x={74} y={330} text="asks" anchor="start" />
      <Label x={160} y={326} text="answers, secrets masked" anchor="start" accent />
      <Label x={186} y={488} text="prompts" anchor="start" />
    </Drawing>
  );
}
