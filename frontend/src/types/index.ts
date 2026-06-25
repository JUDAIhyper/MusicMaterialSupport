export type SearchType = 'artist' | 'album' | 'track'

export interface SearchRequest {
  q: string
  type: SearchType
}

export interface ContentItem {
  source_title: string
  source_url: string
  content: string
  snippet: string
}

export interface Section {
  title: string
  items: ContentItem[]
}

export interface Source {
  title: string
  url: string
}

export interface ResearchResult {
  query: string
  type: SearchType
  title: string
  biography?: Section
  creative_background?: Section
  music_theory?: Section
  reviews?: Section
  sources: Source[]
}

export interface ApiError {
  error: string
}
