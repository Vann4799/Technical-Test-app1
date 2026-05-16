import { ChevronLeft, ChevronRight } from 'lucide-react'
import { Button } from './Button'

export function Pagination({ pagination, onPageChange }) {
  if (!pagination) return null
  const { page, total_pages: totalPages, total } = pagination

  return (
    <div className="flex flex-col gap-3 border-t border-slate-200/80 bg-white px-4 py-3 text-sm text-slate-500 sm:flex-row sm:items-center sm:justify-between">
      <span>
        Total <strong className="font-semibold text-slate-800">{total}</strong> data
      </span>
      <div className="flex items-center gap-2">
        <Button variant="secondary" className="h-9 w-9 px-0" disabled={page <= 1} onClick={() => onPageChange(page - 1)}>
          <ChevronLeft size={16} />
        </Button>
        <span className="min-w-24 text-center font-medium text-slate-700">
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
