import * as DropdownMenu from '@radix-ui/react-dropdown-menu'
import { Check, ChevronDown } from 'lucide-react'

export function DropdownSelect({ value, options, onChange, ariaLabel = 'Pilih opsi', className = '' }) {
  const selected = options.find((option) => String(option.value) === String(value)) ?? options[0]

  return (
    <DropdownMenu.Root>
      <DropdownMenu.Trigger asChild>
        <button
          type="button"
          className={[
            'inline-flex h-11 w-full min-w-0 items-center justify-between gap-3 rounded-lg border border-zinc-200 bg-white/95 px-3.5 text-left text-sm font-semibold text-zinc-700 shadow-sm shadow-zinc-950/[0.03] outline-none transition hover:border-zinc-300 hover:bg-white focus:border-zinc-500 focus:ring-4 focus:ring-zinc-200/70',
            className,
          ].join(' ')}
          aria-label={ariaLabel}
        >
          <span className="truncate">{selected?.label ?? ariaLabel}</span>
          <ChevronDown className="shrink-0 text-zinc-500" size={16} />
        </button>
      </DropdownMenu.Trigger>
      <DropdownMenu.Content
        align="end"
        sideOffset={6}
        className="z-50 min-w-[var(--radix-dropdown-menu-trigger-width)] overflow-hidden rounded-xl border border-zinc-200 bg-white p-1 text-zinc-800 shadow-xl shadow-zinc-950/10"
      >
        {options.map((option) => {
          const active = String(option.value) === String(value)

          return (
            <DropdownMenu.Item
              key={option.value}
              onSelect={() => onChange(option.value)}
              className={[
                'flex cursor-pointer select-none items-center gap-2 rounded-lg px-3 py-2 text-sm font-semibold outline-none transition focus:bg-zinc-100',
                active ? 'text-zinc-950' : 'text-zinc-600',
              ].join(' ')}
            >
              <span className="flex h-4 w-4 items-center justify-center">{active ? <Check size={14} /> : null}</span>
              <span className="truncate">{option.label}</span>
            </DropdownMenu.Item>
          )
        })}
      </DropdownMenu.Content>
    </DropdownMenu.Root>
  )
}
