import { escapeRegExp, tokenize } from './search';

interface Props {
  text: string;
  query: string;
}

export function Highlight({ text, query }: Readonly<Props>) {
  const tokens = tokenize(query);
  if (tokens.length === 0) {
    return text;
  }
  const pattern = new RegExp(`(${tokens.map(escapeRegExp).join('|')})`, 'gi');
  return text.split(pattern).map((part, i, parts) => {
    const offset = parts.slice(0, i).join('').length;
    return i % 2 === 1 ? <mark key={offset}>{part}</mark> : part;
  });
}
