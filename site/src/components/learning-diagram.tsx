import { Arrow, ArrowHeads, Box, Drawing, Figure, Label } from './diagram-parts';
import { LearningStacked } from './learning-diagram-stacked';

export const learningLabel =
  'Your sessions feed your AI app through grove mcp. It spots patterns and proposes AGENTS.md lines for you to review, so the next sessions start with what you learned.';
const caption =
  'grove stores nothing new. The app does the reading and the writing, and every rule it proposes lands as a diff you review.';

export function LearningDiagram() {
  return (
    <Figure caption={caption}>
      <Drawing label={learningLabel} viewBox="0 176 1456 276" variant="wide">
        <ArrowHeads prefix="learn" />
        <Box
          x={64}
          y={200}
          width={240}
          height={104}
          title="Your sessions"
          lines={['every agent, every repo']}
        />
        <Box
          x={424}
          y={200}
          width={240}
          height={104}
          title="Your AI app asks grove"
          lines={['search_sessions', 'read_session']}
        />
        <Box
          x={784}
          y={200}
          width={240}
          height={104}
          title="It spots patterns"
          lines={['decisions · conventions', 'gotchas']}
        />
        <Box
          x={1144}
          y={200}
          width={240}
          height={104}
          title="Proposes AGENTS.md lines"
          lines={['you review the diff']}
          tone="accent"
          compact
        />
        <Arrow prefix="learn" d="M304 252 L419 252" />
        <Arrow prefix="learn" d="M664 252 L779 252" />
        <Arrow prefix="learn" d="M1024 252 L1139 252" />
        <Arrow prefix="learn" d="M1264 304 L1264 400 L184 400" head={false} />
        <Arrow prefix="learn" d="M184 400 L184 309" tone="accent" />
        <Label x={364} y={232} text="grove mcp" />
        <Label x={724} y={420} text="the next sessions start with what you learned" accent />
      </Drawing>
      <LearningStacked label={learningLabel} />
    </Figure>
  );
}
