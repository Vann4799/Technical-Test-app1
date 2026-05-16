export function Button({ children, variant = 'primary', className = '', ...props }) {
  const variants = {
    primary:
      'bg-emerald-600 text-white shadow-sm shadow-emerald-900/10 hover:bg-emerald-700 disabled:bg-emerald-300',
    secondary:
      'border border-slate-200 bg-white/90 text-slate-700 shadow-sm shadow-slate-950/5 hover:border-slate-300 hover:bg-slate-50',
    danger: 'bg-rose-600 text-white shadow-sm shadow-rose-900/10 hover:bg-rose-700 disabled:bg-rose-300',
    ghost: 'text-slate-600 hover:bg-slate-100 hover:text-slate-950',
    soft: 'bg-emerald-50 text-emerald-700 hover:bg-emerald-100',
  }
  return (
    <button
      className={[
        'inline-flex h-10 items-center justify-center gap-2 rounded-lg px-4 text-sm font-semibold tracking-normal transition focus:outline-none focus:ring-2 focus:ring-emerald-500 focus:ring-offset-2 disabled:opacity-80',
        variants[variant],
        className,
      ].join(' ')}
      {...props}
    >
      {children}
    </button>
  )
}
