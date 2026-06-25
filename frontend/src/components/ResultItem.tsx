import type { ContentItem } from '@/types'

interface ResultItemProps {
  item: ContentItem
  onClick?: () => void
}

function extractDomain(url: string): string {
  try {
    return new URL(url).hostname.replace('www.', '')
  } catch {
    return ''
  }
}

function getFaviconUrl(url: string): string {
  try {
    const domain = new URL(url).origin
    return `https://www.google.com/s2/favicons?domain=${domain}&sz=32`
  } catch {
    return ''
  }
}

export function ResultItem({ item, onClick }: ResultItemProps) {
  const domain = extractDomain(item.source_url)
  const favicon = getFaviconUrl(item.source_url)

  return (
    <div
      className="group py-4 border-b border-border/50 last:border-0 cursor-pointer hover:bg-accent/30 -mx-4 px-4 rounded-sm transition-colors"
      onClick={onClick}
    >
      {/* Source: favicon + domain */}
      <div className="flex items-center gap-2 mb-1.5">
        {favicon && (
          <img
            src={favicon}
            alt=""
            className="w-4 h-4 rounded-sm"
            onError={(e) => { (e.target as HTMLImageElement).style.display = 'none' }}
          />
        )}
        <span className="text-xs text-muted-foreground truncate max-w-md">
          {domain}
        </span>
      </div>

      {/* Title */}
      <a
        href={item.source_url}
        target="_blank"
        rel="noopener noreferrer"
        className="text-base font-medium text-primary hover:underline line-clamp-1 mb-1"
        onClick={(e) => e.stopPropagation()}
      >
        {item.source_title || item.source_url}
      </a>

      {/* Snippet */}
      <p className="text-sm text-muted-foreground leading-relaxed line-clamp-3">
        {item.snippet || '暂无摘要'}
      </p>
    </div>
  )
}

// ResultList: paginated list of ResultItems
interface ResultListProps {
  items: ContentItem[]
  page: number
  onPageChange: (page: number) => void
  pageSize: number
  onItemClick: (item: ContentItem) => void
}

export function ResultList({
  items,
  page,
  onPageChange,
  pageSize,
  onItemClick,
}: ResultListProps) {
  const totalPages = Math.ceil(items.length / pageSize)
  const startIdx = (page - 1) * pageSize
  const pageItems = items.slice(startIdx, startIdx + pageSize)

  return (
    <>
      <div>
        {pageItems.map((item, i) => (
          <ResultItem
            key={startIdx + i}
            item={item}
            onClick={() => onItemClick(item)}
          />
        ))}
      </div>

      {totalPages > 1 && (
        <div className="flex items-center justify-center gap-3 mt-4 pt-2">
          <button
            onClick={() => onPageChange(page - 1)}
            disabled={page <= 1}
            className="text-xs px-3 py-1.5 rounded-md border border-border hover:bg-accent disabled:opacity-30 disabled:cursor-not-allowed transition-colors"
          >
            ← 上一页
          </button>
          <span className="text-xs text-muted-foreground">
            第 {page} / {totalPages} 页
          </span>
          <button
            onClick={() => onPageChange(page + 1)}
            disabled={page >= totalPages}
            className="text-xs px-3 py-1.5 rounded-md border border-border hover:bg-accent disabled:opacity-30 disabled:cursor-not-allowed transition-colors"
          >
            下一页 →
          </button>
        </div>
      )}
    </>
  )
}
