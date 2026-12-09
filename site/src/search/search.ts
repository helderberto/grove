import { searchIndex, suggestionIds, type SearchEntry } from './search-index';

const limit = 20;

export function tokenize(query: string): string[] {
  return query.toLowerCase().split(/\s+/).filter(Boolean);
}

export function escapeRegExp(text: string): string {
  return text.replace(/[.*+?^${}()|[\]\\]/g, '\\$&');
}

function startsWord(field: string, token: string): boolean {
  return new RegExp(`(^|[^a-z0-9])${escapeRegExp(token)}`).test(field);
}

function scoreToken(entry: SearchEntry, token: string): number {
  const title = entry.title.toLowerCase();
  const section = entry.section.toLowerCase();
  const text = entry.text.toLowerCase();
  if (title === token) {
    return 100;
  }
  if (title.startsWith(token)) {
    return 70;
  }
  if (startsWord(title, token)) {
    return 50;
  }
  if (title.includes(token)) {
    return 30;
  }
  if (startsWord(section, token)) {
    return 15;
  }
  if (startsWord(text, token)) {
    return 12;
  }
  return text.includes(token) ? 6 : 0;
}

function score(entry: SearchEntry, tokens: readonly string[]): number {
  const scores = tokens.map((t) => scoreToken(entry, t));
  return scores.includes(0) ? 0 : scores.reduce((a, b) => a + b, 0) + (entry.heading ? 5 : 0);
}

export function search(query: string, entries: readonly SearchEntry[] = searchIndex) {
  const tokens = tokenize(query);
  if (tokens.length === 0) {
    return suggestionIds.flatMap((id) => entries.filter((e) => e.id === id));
  }
  return entries
    .map((entry, order) => ({ entry, order, points: score(entry, tokens) }))
    .filter((r) => r.points > 0)
    .toSorted((a, b) => b.points - a.points || a.order - b.order)
    .slice(0, limit)
    .map((r) => r.entry);
}
