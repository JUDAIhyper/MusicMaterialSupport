import { useState, useCallback } from 'react'
import { SearchPage } from '@/pages/SearchPage'
import { ResultsPage } from '@/pages/ResultsPage'
import { searchMusic } from '@/lib/api'
import type { SearchType, ResearchResult } from '@/types'
import './index.css'

type Page = 'search' | 'results'

function App() {
  const [page, setPage] = useState<Page>('search')
  const [loading, setLoading] = useState(false)
  const [error, setError] = useState<string | null>(null)
  const [result, setResult] = useState<ResearchResult | null>(null)
  const [lastSearch, setLastSearch] = useState<{ query: string; type: SearchType } | null>(null)

  const handleSearch = useCallback(async (query: string, type: SearchType) => {
    setLoading(true)
    setError(null)
    setLastSearch({ query, type })
    setPage('results')

    try {
      const data = await searchMusic({ q: query, type })
      setResult(data)
    } catch (err) {
      setError(err instanceof Error ? err.message : '搜索失败，请稍后重试')
    } finally {
      setLoading(false)
    }
  }, [])

  const handleBack = useCallback(() => {
    setPage('search')
    setError(null)
  }, [])

  const handleRetry = useCallback(() => {
    if (lastSearch) {
      handleSearch(lastSearch.query, lastSearch.type)
    }
  }, [lastSearch, handleSearch])

  return (
    <div className="min-h-screen bg-background text-foreground">
      {page === 'search' && (
        <SearchPage onSearch={handleSearch} loading={loading} />
      )}
      {page === 'results' && (
        <ResultsPage
          result={result}
          loading={loading}
          error={error}
          onBack={handleBack}
          onRetry={handleRetry}
          onSearch={handleSearch}
        />
      )}
    </div>
  )
}

export default App
