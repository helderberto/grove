import { Arrow, ArrowHeads, Box, Drawing, Label } from './diagram-parts';

interface LearningStackedProps {
  label: string;
}

export function LearningStacked({ label }: Readonly<LearningStackedProps>) {
  return (
    <Drawing label={label} viewBox="0 0 352 584" variant="stacked">
      <ArrowHeads prefix="learns" />
      <Box
        x={12}
        y={16}
        width={252}
        height={96}
        title="Your sessions"
        lines={['every agent, every repo']}
        compact
      />
      <Box
        x={12}
        y={168}
        width={252}
        height={96}
        title="Your AI app asks grove"
        lines={['search_sessions', 'read_session']}
        compact
      />
      <Box
        x={12}
        y={320}
        width={252}
        height={96}
        title="It spots patterns"
        lines={['decisions · conventions', 'gotchas']}
        compact
      />
      <Box
        x={12}
        y={472}
        width={252}
        height={96}
        title="Proposes AGENTS.md lines"
        lines={['you review the diff']}
        tone="accent"
        compact
      />
      <Arrow prefix="learns" d="M138 112 L138 163" />
      <Arrow prefix="learns" d="M138 264 L138 315" />
      <Arrow prefix="learns" d="M138 416 L138 467" />
      <Arrow prefix="learns" d="M264 520 L282 520 L282 64" head={false} />
      <Arrow prefix="learns" d="M282 64 L269 64" tone="accent" />
      <Label x={148} y={138} text="grove mcp" anchor="start" />
      <Label x={322} y={292} text="the next sessions start with what you learned" accent rotate />
    </Drawing>
  );
}
