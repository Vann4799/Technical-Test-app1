import { Search } from 'lucide-react'
import { inputClass } from './Field'

export function DataToolbar({ search, onSearch, placeholder = 'Cari data...', children }) {
  return (
    <div className="grid gap-3 border-b border-zinc-200/80 bg-zinc-50/70 p-3 sm:p-4 lg:grid-cols-[minmax(260px,420px)_minmax(320px,1fr)] lg:items-center">
      <div className="relative w-full">
        <Search className="pointer-events-none absolute left-3.5 top-1/2 -translate-y-1/2 text-zinc-400" size={17} />
        <input
          className={`${inputClass} bg-white pl-10`}
          value={search}
          onChange={(event) => onSearch(event.target.value)}
          placeholder={placeholder}
        />
      </div>
      <div className="grid grid-cols-1 gap-2 sm:grid-cols-2 lg:flex lg:items-center lg:justify-end lg:[&>*]:min-w-0 lg:[&>*]:w-[190px] lg:[&>a]:w-auto">
        {children}
      </div>
    </div>
  )
}
