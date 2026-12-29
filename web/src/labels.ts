export type Labels = Record<string, string>

/** Reads "key=value" lines; a line without "=" keeps an empty value, which the server refuses. */
export function parseLabels(text: string): Labels {
  return Object.fromEntries(text.split('\n').map((line) => line.trim()).filter(Boolean).map((line) => {
    const at = line.indexOf('=')
    return at < 0 ? [line, ''] : [line.slice(0, at).trim(), line.slice(at + 1).trim()]
  }))
}

export const printLabels = (labels: Labels) => Object.entries(labels).map(([k, v]) => `${k}=${v}`).join('\n')
