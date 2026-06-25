import ReactMarkdown from 'react-markdown'
import remarkGfm from 'remark-gfm'

interface MarkdownRendererProps {
  content: string
}

export function MarkdownRenderer({ content }: MarkdownRendererProps) {
  return (
    <div className="prose prose-sm dark:prose-invert max-w-none
      prose-headings:mt-4 prose-headings:mb-2 prose-headings:scroll-mt-16
      prose-h2:text-lg prose-h2:font-bold prose-h2:border-b prose-h2:pb-1
      prose-h3:text-base prose-h3:font-semibold
      prose-hr:my-4 prose-hr:border-border
      prose-p:leading-relaxed prose-p:text-sm
      prose-a:text-primary prose-a:underline prose-a:decoration-primary/30 hover:prose-a:decoration-primary
      prose-img:rounded-md prose-img:max-w-full
      prose-blockquote:border-l-primary prose-blockquote:text-muted-foreground
      prose-code:text-xs prose-code:bg-muted prose-code:px-1 prose-code:py-0.5 prose-code:rounded
      prose-pre:bg-muted prose-pre:text-sm prose-pre:rounded-md
      prose-table:text-sm
      prose-th:px-3 prose-th:py-2 prose-th:text-left prose-th:font-semibold
      prose-td:px-3 prose-td:py-2
      prose-li:text-sm prose-li:leading-relaxed
      prose-strong:font-semibold"
    >
      <ReactMarkdown remarkPlugins={[remarkGfm]}>
        {content}
      </ReactMarkdown>
    </div>
  )
}
