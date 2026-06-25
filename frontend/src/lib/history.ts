const HISTORY_KEY = 'music-search-history'
const MAX_HISTORY = 10

export interface SearchHistoryItem {
  query: string
  type: string
  timestamp: number
}

export function getSearchHistory(): SearchHistoryItem[] {
  try {
    const raw = localStorage.getItem(HISTORY_KEY)
    return raw ? JSON.parse(raw) : []
  } catch {
    return []
  }
}

export function addToHistory(query: string, type: string): void {
  const history = getSearchHistory()
  // Remove duplicate
  const filtered = history.filter(h => !(h.query === query && h.type === type))
  filtered.unshift({ query, type, timestamp: Date.now() })
  // Keep only MAX_HISTORY items
  localStorage.setItem(HISTORY_KEY, JSON.stringify(filtered.slice(0, MAX_HISTORY)))
}

export function clearHistory(): void {
  localStorage.removeItem(HISTORY_KEY)
}
