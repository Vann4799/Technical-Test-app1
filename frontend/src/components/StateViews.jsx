import { AlertCircle, Database, Loader2 } from 'lucide-react'
import { getErrorMessage } from '../api/client'

export function LoadingState({ label = 'Memuat data...' }) {
  return (
    <div className="flex min-h-44 items-center justify-center gap-3 rounded-xl border border-dashed border-zinc-200 bg-white/80 text-sm font-medium text-zinc-500">
      <Loader2 className="animate-spin text-zinc-700" size={20} />
      {label}
    </div>
  )
}

export function ErrorState({ error }) {
  return (
    <div className="flex min-h-44 items-center justify-center gap-3 rounded-xl border border-rose-100 bg-rose-50 px-4 text-sm font-semibold text-rose-700">
      <AlertCircle size={18} />
      {getErrorMessage(error)}
    </div>
  )
}

export function EmptyState({ label = 'Belum ada data.' }) {
  return (
    <div className="flex flex-col items-center justify-center rounded-xl border border-dashed border-zinc-200 bg-white/80 px-4 py-12 text-center text-sm text-zinc-500">
      <div className="mb-3 flex h-11 w-11 items-center justify-center rounded-full bg-zinc-100 text-zinc-500">
        <Database size={19} />
      </div>
      <p className="font-semibold text-zinc-700">{label}</p>
    </div>
  )
}
