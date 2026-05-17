import { ChevronLeft, ChevronRight } from 'lucide-react'
import { Button } from './Button'

export function Pagination({ pagination, onPageChange }) {
  if (!pagination) return null
  const { page, total_pages: totalPages, total } = pagination

  return (
    <div className="flex flex-col gap-3 border-t border-zinc-200/80 bg-white/80 px-3 py-3 text-sm text-zinc-500 sm:flex-row sm:items-center sm:justify-between sm:px-4">
      <span>
        Total <strong className="font-semibold text-zinc-800">{total}</strong> data
      </span>
      <div className="flex items-center justify-between gap-2 sm:justify-start">
        <Button variant="secondary" className="h-9 w-9 px-0" disabled={page <= 1} onClick={() => onPageChange(page - 1)}>
          <ChevronLeft size={16} />
        </Button>
        <span className="min-w-24 text-center font-medium text-zinc-700">
          {page} / {Math.max(totalPages, 1)}
        </span>
        <Button
          variant="secondary"
          className="h-9 w-9 px-0"
          disabled={page >= totalPages}
          onClick={() => onPageChange(page + 1)}
        >
          <ChevronRight size={16} />
        </Button>
      </div>
    </div>
  )
}
