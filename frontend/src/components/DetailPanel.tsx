import { MarkdownRenderer } from '@/components/MarkdownRenderer'
import type { ContentItem } from '@/types'

interface DetailPanelProps {
  item: ContentItem
  onClose: () => void
}

export function DetailPanel({ item, onClose }: DetailPanelProps) {
  return (
    <div className="fixed inset-0 z-50 bg-background/80 backdrop-blur-sm flex justify-end">
      <div className="absolute inset-0" onClick={onClose} />

      <div className="relative w-full max-w-3xl bg-background border-l border-border h-full overflow-y-auto shadow-2xl animate-in slide-in-from-right duration-300">
        {/* Header */}
        <div className="sticky top-0 z-10 bg-background border-b border-border px-6 py-4">
          <div className="flex items-start justify-between gap-4">
            <div className="min-w-0 flex-1">
              <a
                href={item.source_url}
                target="_blank"
                rel="noopener noreferrer"
                className="text-lg font-semibold text-primary hover:underline line-clamp-2"
              >
                {item.source_title}
              </a>
              <p className="text-xs text-muted-foreground mt-1 truncate">
                {item.source_url}
              </p>
            </div>
            <button
              onClick={onClose}
              className="text-sm text-muted-foreground hover:text-foreground transition-colors shrink-0 px-3 py-1 border border-border rounded-md hover:bg-accent"
            >
              ✕ 关闭
            </button>
          </div>
        </div>

        {/* Content */}
        <div className="px-6 py-6">
          <MarkdownRenderer content={item.content} />
        </div>

        {/* Footer */}
        <div className="sticky bottom-0 bg-background border-t border-border px-6 py-3 flex justify-between">
          <button
            onClick={onClose}
            className="text-sm px-4 py-2 border border-border rounded-md hover:bg-accent transition-colors"
          >
            ← 返回结果列表
          </button>
          <a
            href={item.source_url}
            target="_blank"
            rel="noopener noreferrer"
            className="text-sm px-4 py-2 bg-primary text-primary-foreground rounded-md hover:bg-primary/90 transition-colors"
          >
            🔗 访问原文
          </a>
        </div>
      </div>
    </div>
  )
}
