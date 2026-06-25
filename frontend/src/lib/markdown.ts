import { marked } from 'marked'

export function renderMarkdown(content: string): string {
  try {
    const result = marked(content, { async: false })
    // In newer versions of marked, the return might be a Promise
    // For sync usage, we handle it directly
    if (typeof result === 'string') {
      return result
    }
    return content
  } catch {
    return content
  }
}
