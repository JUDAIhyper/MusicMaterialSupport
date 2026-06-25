import type { SearchRequest, ResearchResult, ApiError } from '@/types'

const API_BASE = '/api/v1'

export async function searchMusic(req: SearchRequest): Promise<ResearchResult> {
  const params = new URLSearchParams({
    q: req.q,
    type: req.type,
  })

  const response = await fetch(`${API_BASE}/search?${params}`)

  if (!response.ok) {
    const error: ApiError = await response.json()
    throw new Error(error.error || `Search failed (${response.status})`)
  }

  return response.json()
}

export async function healthCheck(): Promise<boolean> {
  try {
    const response = await fetch(`${API_BASE}/health`)
    return response.ok
  } catch {
    return false
  }
}
