import styles from './diagram.module.css';
import { Arrow, ArrowHeads, Box, Drawing, Figure, Label } from './diagram-parts';
import { McpStacked } from './mcp-diagram-stacked';

export const mcpLabel =
  'Session files on your machine are read by grove mcp, which answers your AI app with secrets masked. Only the app talks to its model, outside grove.';
const caption =
  'grove opens no port. Your AI app starts it and reads only what it asks for. What the app sends to its model is up to the app.';

export function McpDiagram() {
  return (
    <Figure caption={caption}>
      <Drawing label={mcpLabel} viewBox="0 128 1456 360" variant="wide">
        <ArrowHeads prefix="mcp" />
        <rect x={64} y={152} width={1016} height={312} rx={16} className={styles.boundary} />
        <text
          x={88}
          y={176}
          dominantBaseline="central"
          className={`${styles.label} ${styles.eyebrow}`}
        >
          YOUR MACHINE
        </text>
        <Box
          x={104}
          y={260}
          width={216}
          height={104}
          title="Session files"
          lines={['~/.claude · ~/.codex', '~/.gemini']}
        />
        <Box
          x={424}
          y={260}
          width={216}
          height={104}
          title="grove mcp"
          lines={['read-only · stdio']}
          tone="accent"
        />
        <Box
          x={840}
          y={260}
          width={216}
          height={104}
          title="Your AI app"
          lines={['Claude Code · Desktop', 'Cursor']}
        />
        <Box
          x={1176}
          y={260}
          width={216}
          height={104}
          title="Its model"
          lines={['outside grove']}
          tone="dashed"
        />
        <Arrow prefix="mcp" d="M320 312 L419 312" />
        <Arrow prefix="mcp" d="M840 295 L645 295" />
        <Arrow prefix="mcp" d="M640 329 L835 329" tone="accent" />
        <Arrow prefix="mcp" d="M1056 312 L1171 312" dashed />
        <Label x={372} y={292} text="reads" />
        <Label x={740} y={275} text="asks" />
        <Label x={740} y={349} text="answers, secrets masked" accent />
        <Label x={1128} y={292} text="prompts" />
      </Drawing>
      <McpStacked label={mcpLabel} />
    </Figure>
  );
}
