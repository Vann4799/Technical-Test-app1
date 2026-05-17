export function Field({ label, error, children }) {
  return (
    <label className="block">
      <span className="mb-2 block text-[13px] font-semibold text-zinc-700">{label}</span>
      {children}
      {error ? <span className="mt-1.5 block text-xs font-semibold text-rose-600">{error}</span> : null}
    </label>
  )
}

export const inputClass =
  'h-11 w-full rounded-lg border border-zinc-200 bg-white/95 px-3.5 text-sm font-medium text-zinc-950 outline-none transition placeholder:font-normal placeholder:text-zinc-400 focus:border-zinc-500 focus:ring-4 focus:ring-zinc-200/70'

export const textareaClass =
  'min-h-28 w-full rounded-lg border border-zinc-200 bg-white/95 px-3.5 py-3 text-sm font-medium text-zinc-950 outline-none transition placeholder:font-normal placeholder:text-zinc-400 focus:border-zinc-500 focus:ring-4 focus:ring-zinc-200/70'

export const selectClass =
  'h-11 w-full rounded-lg border border-zinc-200 bg-white/95 px-3.5 text-sm font-semibold text-zinc-700 outline-none transition focus:border-zinc-500 focus:ring-4 focus:ring-zinc-200/70'
