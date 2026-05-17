import * as DropdownMenu from '@radix-ui/react-dropdown-menu'
import { ChevronDown, Download, FileJson, FileSpreadsheet, FileText } from 'lucide-react'

const formats = [
  { value: 'excel', label: 'Excel', icon: FileSpreadsheet },
  { value: 'pdf', label: 'PDF', icon: FileText },
  { value: 'csv', label: 'CSV', icon: FileSpreadsheet },
  { value: 'json', label: 'JSON', icon: FileJson },
]

export function ExportMenu({ onExport, disabled = false, loading = false }) {
  return (
    <DropdownMenu.Root>
      <DropdownMenu.Trigger asChild>
        <button
          type="button"
          disabled={disabled || loading}
          className="inline-flex h-10 items-center justify-center gap-2 rounded-lg border border-zinc-200 bg-white/90 px-4 text-sm font-semibold text-zinc-700 shadow-sm shadow-zinc-950/5 transition hover:border-zinc-300 hover:bg-zinc-50 hover:text-zinc-950 focus:outline-none focus:ring-2 focus:ring-zinc-500 focus:ring-offset-2 disabled:cursor-not-allowed disabled:opacity-60"
        >
          <Download size={16} />
          {loading ? 'Exporting' : 'Export'}
          <ChevronDown size={15} className="opacity-70" />
        </button>
      </DropdownMenu.Trigger>
      <DropdownMenu.Portal>
        <DropdownMenu.Content
          sideOffset={8}
          align="end"
          className="z-50 min-w-44 overflow-hidden rounded-xl border border-zinc-200 bg-white p-1.5 text-zinc-800 shadow-xl shadow-zinc-950/10"
        >
          {formats.map((format) => {
            const Icon = format.icon

            return (
              <DropdownMenu.Item
                key={format.value}
                onSelect={() => onExport(format.value)}
                className="flex cursor-pointer select-none items-center gap-2 rounded-lg px-3 py-2 text-sm font-semibold outline-none transition hover:bg-zinc-100 focus:bg-zinc-100"
              >
                <Icon size={16} />
                {format.label}
              </DropdownMenu.Item>
            )
          })}
        </DropdownMenu.Content>
      </DropdownMenu.Portal>
    </DropdownMenu.Root>
  )
}
