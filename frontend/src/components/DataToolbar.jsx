import { Search } from 'lucide-react'
import { inputClass } from './Field'

export function DataToolbar({ search, onSearch, children }) {
  return (
    <div className="flex flex-col gap-3 border-b border-slate-200/80 bg-slate-50/60 p-4 lg:flex-row lg:items-center lg:justify-between">
      <div className="relative w-full lg:max-w-sm">
        <Search className="pointer-events-none absolute left-3.5 top-1/2 -translate-y-1/2 text-slate-400" size={17} />
        <input
          className={`${inputClass} bg-white pl-10`}
          value={search}
          onChange={(event) => onSearch(event.target.value)}
          placeholder="Cari nama, NIM, fakultas..."
        />
      </div>
      <div className="flex flex-wrap gap-2">{children}</div>
    </div>
  )
}
