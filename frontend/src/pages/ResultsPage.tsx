import { useState, useCallback } from 'react'
import { Input } from '@/components/ui/input'
import { Button } from '@/components/ui/button'
import { Badge } from '@/components/ui/badge'
import { Tabs, TabsList, TabsTrigger } from '@/components/ui/tabs'
import { Skeleton } from '@/components/ui/skeleton'
import { ResultList } from '@/components/ResultItem'
import { DetailPanel } from '@/components/DetailPanel'
import type { ResearchResult, SearchType, Section, ContentItem } from '@/types'

interface ResultsPageProps {
  result: ResearchResult | null
  loading: boolean
  error: string | null
  onBack: () => void
  onRetry: () => void
  onSearch: (query: string, type: SearchType) => void
}

const typeBadge: Record<SearchType, string> = {
  artist: '🎤 音乐人',
  album: '💿 专辑',
  track: '🎵 单曲',
}

const PAGE_SIZE = 5

interface SectionTab {
  key: string
  emoji: string
  label: string
  getter: (r: ResearchResult) => Section | undefined
}

const SECTION_TABS: SectionTab[] = [
  { key: 'biography', emoji: '📖', label: '生平事迹', getter: r => r.biography },
  { key: 'creative',  emoji: '🎨', label: '创作背景', getter: r => r.creative_background },
  { key: 'theory',    emoji: '🎼', label: '乐理分析', getter: r => r.music_theory },
  { key: 'reviews',   emoji: '⭐', label: '乐评资料', getter: r => r.reviews },
]

export function ResultsPage({ result, loading, error, onBack, onRetry, onSearch }: ResultsPageProps) {
  const availableTabs = result
    ? SECTION_TABS.filter(t => t.getter(result)?.items?.length)
    : []
  const [activeTab, setActiveTab] = useState<string>(availableTabs[0]?.key || 'biography')
  const [pages, setPages] = useState<Record<string, number>>({
    biography: 1, creative: 1, theory: 1, reviews: 1,
  })
  const [detailItem, setDetailItem] = useState<ContentItem | null>(null)
  const [searchQuery, setSearchQuery] = useState(result?.query || '')
  const [searchType, setSearchType] = useState<SearchType>(result?.type || 'artist')

  const handleSearch = useCallback(() => {
    const q = searchQuery.trim()
    if (q) onSearch(q, searchType)
  }, [searchQuery, searchType, onSearch])

  const handleKeyDown = (e: React.KeyboardEvent) => {
    if (e.key === 'Enter') handleSearch()
  }

  const setPage = (key: string, p: number) => {
    setPages(prev => ({ ...prev, [key]: p }))
  }

  const activeSection = result
    ? SECTION_TABS.find(t => t.key === activeTab)?.getter(result)
    : undefined
  const activeSectionDef = SECTION_TABS.find(t => t.key === activeTab)

  const totalResults = result
    ? SECTION_TABS.reduce((sum, t) => sum + (t.getter(result)?.items?.length || 0), 0)
    : 0

  if (loading) {
    return <div className="w-full px-6 py-4"><LoadingSkeleton /></div>
  }

  if (error) {
    return (
      <div className="w-full px-6 py-4">
        <Button variant="ghost" onClick={onBack} className="mb-4">← 返回首页</Button>
        <div className="text-center py-20">
          <p className="text-4xl mb-4">😔</p>
          <p className="text-lg text-muted-foreground mb-4">{error}</p>
          <Button onClick={onRetry}>重试</Button>
        </div>
      </div>
    )
  }

  return (
    <div className="w-full min-h-screen">
      {/* Sticky search bar */}
      <div className="sticky top-0 z-30 bg-background/95 backdrop-blur border-b border-border">
        <div className="w-full px-6 py-3 flex items-center gap-4">
          <button onClick={onBack} className="text-xl font-bold shrink-0 hover:opacity-80 transition-opacity">
            🎵 Music Support
          </button>
          <div className="flex-1 max-w-3xl flex gap-2">
            <Tabs value={searchType} onValueChange={(v) => setSearchType(v as SearchType)}>
              <TabsList className="h-9">
                <TabsTrigger value="artist" className="text-xs px-2">🎤</TabsTrigger>
                <TabsTrigger value="album" className="text-xs px-2">💿</TabsTrigger>
                <TabsTrigger value="track" className="text-xs px-2">🎵</TabsTrigger>
              </TabsList>
            </Tabs>
            <Input
              value={searchQuery}
              onChange={(e) => setSearchQuery(e.target.value)}
              onKeyDown={handleKeyDown}
              className="h-9"
              placeholder="搜索..."
            />
            <Button onClick={handleSearch} size="sm" className="h-9 px-4">搜索</Button>
          </div>
          {result && (
            <span className="text-xs text-muted-foreground shrink-0 hidden md:block">
              约 {totalResults} 条结果
            </span>
          )}
        </div>
      </div>

      {/* Body */}
      {result && (
        <div className="w-full px-6 py-6 flex gap-8">
          {/* Main column */}
          <div className="flex-1 min-w-0 max-w-5xl">
            {/* Title */}
            <div className="mb-5">
              <div className="flex items-center gap-3 mb-1">
                <h1 className="text-2xl font-bold">{result.title}</h1>
                <Badge variant="secondary">{typeBadge[result.type]}</Badge>
              </div>
              <p className="text-sm text-muted-foreground">
                共 {totalResults} 条来自 {result.sources?.length || 0} 个来源的研究结果
              </p>
            </div>

            {/* Section tabs */}
            {availableTabs.length > 0 ? (
              <>
                <Tabs value={activeTab} onValueChange={setActiveTab}>
                  <TabsList className="h-10 w-full justify-start gap-1 overflow-x-auto">
                    {availableTabs.map(tab => {
                      const count = tab.getter(result)?.items?.length || 0
                      return (
                        <TabsTrigger
                          key={tab.key}
                          value={tab.key}
                          className="text-sm px-3 gap-1.5 whitespace-nowrap"
                        >
                          <span>{tab.emoji}</span>
                          <span>{tab.label}</span>
                          <span className="text-[10px] text-muted-foreground bg-muted rounded-full px-1.5 py-0.5 ml-0.5">
                            {count}
                          </span>
                        </TabsTrigger>
                      )
                    })}
                  </TabsList>
                </Tabs>

                {/* Tab content */}
                <div className="mt-4">
                  {activeSection && activeSection.items?.length > 0 && activeSectionDef ? (
                    <ResultList
                      items={activeSection.items}
                      page={pages[activeTab] || 1}
                      onPageChange={(p) => setPage(activeTab, p)}
                      pageSize={PAGE_SIZE}
                      onItemClick={setDetailItem}
                    />
                  ) : (
                    <div className="text-center py-16 text-muted-foreground">
                      暂无该分类的结果
                    </div>
                  )}
                </div>
              </>
            ) : (
              <div className="text-center py-20">
                <p className="text-3xl mb-3">🔍</p>
                <p className="text-muted-foreground">暂未找到相关内容，请尝试其他关键词</p>
              </div>
            )}
          </div>

          {/* Sidebar: sources */}
          {result.sources && result.sources.length > 0 && (
            <aside className="hidden lg:block w-64 shrink-0">
              <div className="sticky top-20">
                <h3 className="text-sm font-semibold mb-3 text-muted-foreground">📚 数据来源</h3>
                <ul className="space-y-2">
                  {result.sources.map((source, i) => (
                    <li key={i}>
                      <a
                        href={source.url}
                        target="_blank"
                        rel="noopener noreferrer"
                        className="text-xs text-primary hover:underline line-clamp-2 leading-relaxed block"
                      >
                        {source.title || source.url}
                      </a>
                    </li>
                  ))}
                </ul>
              </div>
            </aside>
          )}
        </div>
      )}

      {/* Detail panel */}
      {detailItem && (
        <DetailPanel item={detailItem} onClose={() => setDetailItem(null)} />
      )}
    </div>
  )
}

function LoadingSkeleton() {
  return (
    <div className="max-w-4xl py-6">
      <Skeleton className="h-6 w-32 mb-6" />
      <Skeleton className="h-8 w-1/2 mb-2" />
      <Skeleton className="h-4 w-1/3 mb-8" />
      <div className="flex gap-2 mb-6">
        {[1, 2, 3, 4].map(i => <Skeleton key={i} className="h-9 w-28 rounded-md" />)}
      </div>
      {[1, 2, 3, 4, 5].map((i) => (
        <div key={i} className="py-4 border-b space-y-2">
          <Skeleton className="h-3 w-40" />
          <Skeleton className="h-5 w-3/4" />
          <Skeleton className="h-3 w-full" />
          <Skeleton className="h-3 w-2/3" />
        </div>
      ))}
    </div>
  )
}
