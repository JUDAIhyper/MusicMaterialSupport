import { useState, useCallback } from 'react'
import { Input } from '@/components/ui/input'
import { Button } from '@/components/ui/button'
import { Tabs, TabsList, TabsTrigger } from '@/components/ui/tabs'
import type { SearchType } from '@/types'
import { getSearchHistory, addToHistory, clearHistory } from '@/lib/history'

interface SearchPageProps {
  onSearch: (query: string, type: SearchType) => void
  loading: boolean
}

const typeLabels: Record<SearchType, string> = {
  artist: '🎤 音乐人',
  album: '💿 专辑',
  track: '🎵 单曲',
}

export function SearchPage({ onSearch, loading }: SearchPageProps) {
  const [query, setQuery] = useState('')
  const [searchType, setSearchType] = useState<SearchType>('artist')
  const [history, setHistory] = useState(getSearchHistory())

  const handleSearch = useCallback(() => {
    const trimmed = query.trim()
    if (!trimmed) return
    addToHistory(trimmed, searchType)
    setHistory(getSearchHistory())
    onSearch(trimmed, searchType)
  }, [query, searchType, onSearch])

  const handleKeyDown = (e: React.KeyboardEvent) => {
    if (e.key === 'Enter' && !loading) handleSearch()
  }

  const handleHistoryClick = (q: string, t: string) => {
    setQuery(q)
    setSearchType(t as SearchType)
    onSearch(q, t as SearchType)
  }

  const handleClearHistory = () => {
    clearHistory()
    setHistory([])
  }

  return (
    <div className="flex flex-col items-center justify-center min-h-[80vh] px-4">
      {/* Logo / Title */}
      <div className="text-center mb-10">
        <h1 className="text-5xl font-bold tracking-tight mb-3">
          🎵 Music Support
        </h1>
        <p className="text-muted-foreground text-lg">
          搜索音乐人、专辑或单曲，探索生平事迹、创作背景、乐理分析与乐评资料
        </p>
      </div>

      {/* Search Box */}
      <div className="w-full max-w-2xl space-y-4">
        <Tabs
          value={searchType}
          onValueChange={(v) => setSearchType(v as SearchType)}
        >
          <TabsList className="grid w-full grid-cols-3">
            <TabsTrigger value="artist">🎤 音乐人</TabsTrigger>
            <TabsTrigger value="album">💿 专辑</TabsTrigger>
            <TabsTrigger value="track">🎵 单曲</TabsTrigger>
          </TabsList>
        </Tabs>

        <div className="flex gap-2">
          <Input
            placeholder={`输入${typeLabels[searchType]}名称...`}
            value={query}
            onChange={(e) => setQuery(e.target.value)}
            onKeyDown={handleKeyDown}
            className="text-lg h-12"
            disabled={loading}
          />
          <Button
            onClick={handleSearch}
            disabled={loading || !query.trim()}
            className="h-12 px-8"
          >
            {loading ? '搜索中...' : '搜索'}
          </Button>
        </div>
      </div>

      {/* Search History */}
      {history.length > 0 && (
        <div className="w-full max-w-2xl mt-8">
          <div className="flex items-center justify-between mb-2">
            <span className="text-sm text-muted-foreground">最近搜索</span>
            <Button
              variant="ghost"
              size="sm"
              onClick={handleClearHistory}
              className="text-xs text-muted-foreground"
            >
              清除
            </Button>
          </div>
          <div className="flex flex-wrap gap-2">
            {history.map((item, i) => (
              <button
                key={`${item.query}-${item.type}-${i}`}
                onClick={() => handleHistoryClick(item.query, item.type)}
                className="text-sm px-3 py-1.5 bg-secondary text-secondary-foreground rounded-md hover:bg-accent transition-colors"
              >
                {typeLabels[item.type as SearchType]?.split(' ')[0]} {item.query}
              </button>
            ))}
          </div>
        </div>
      )}
    </div>
  )
}
