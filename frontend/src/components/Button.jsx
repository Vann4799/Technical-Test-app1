export function Button({ children, variant = 'primary', className = '', ...props }) {
  const variants = {
    primary:
      'border border-zinc-800 bg-zinc-950 text-white shadow-sm shadow-zinc-950/15 hover:bg-zinc-800 disabled:border-zinc-300 disabled:bg-zinc-300',
    secondary:
      'border border-zinc-200 bg-white/90 text-zinc-700 shadow-sm shadow-zinc-950/5 hover:border-zinc-300 hover:bg-zinc-50',
    danger: 'bg-rose-600 text-white shadow-sm shadow-rose-900/10 hover:bg-rose-700 disabled:bg-rose-300',
    ghost: 'text-zinc-600 hover:bg-zinc-100 hover:text-zinc-950',
    soft:
      'border border-zinc-200 bg-zinc-100 text-zinc-800 hover:border-zinc-300 hover:bg-zinc-200 hover:text-zinc-950',
  }
  return (
    <button
      className={[
        'inline-flex h-10 items-center justify-center gap-2 rounded-lg px-4 text-sm font-semibold tracking-normal transition focus:outline-none focus:ring-2 focus:ring-zinc-500 focus:ring-offset-2 disabled:opacity-80 [&_svg]:shrink-0',
        variants[variant],
        className,
      ].join(' ')}
      {...props}
    >
      {children}
    </button>
  )
}
