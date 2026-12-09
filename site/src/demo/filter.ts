export interface DemoSession {
  repo: string
  worktree: string
  branch: string
  agent: string
  first: string
  last: string
  age: string
  favorite?: boolean
}

export interface Highlight {
  pre: string
  hit: string
  post: string
}

export interface Match {
  session: DemoSession
  match: Highlight
}

type Field = 'repo' | 'agent' | 'branch'

const fields: Field[] = ['repo', 'agent', 'branch']

function parse(query: string) {
  const terms: [Field, string][] = []
  const words: string[] = []
  for (const word of query.trim().split(/\s+/).filter(Boolean)) {
    const [name, ...rest] = word.split(':')
    const field = fields.find((f) => f === name.toLowerCase())
    if (rest.length === 0 || !field) {
      words.push(word.toLowerCase())
      continue
    }
    const value = rest.join(':').toLowerCase()
    if (value) {
      terms.push([field, value])
    }
  }
  return { terms, text: words.join(' ') }
}

function split(first: string, text: string): Highlight {
  const at = text ? first.toLowerCase().indexOf(text) : -1
  if (at < 0) {
    return { pre: first, hit: '', post: '' }
  }
  return { pre: first.slice(0, at), hit: first.slice(at, at + text.length), post: first.slice(at + text.length) }
}

export function filterSessions(list: DemoSession[], query: string): Match[] {
  const { terms, text } = parse(query)
  return list
    .filter((s) => terms.every(([f, v]) => s[f].toLowerCase().includes(v)))
    .filter((s) => !text || [s.repo, s.worktree, s.branch, s.first, s.last].join(' ').toLowerCase().includes(text))
    .map((session) => ({ session, match: split(session.first, text) }))
}
