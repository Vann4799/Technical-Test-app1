export function Panel({ children, className = '' }) {
  return (
    <section
      className={[
        'rounded-xl border border-slate-200/80 bg-white/95 shadow-[0_18px_45px_rgba(15,23,42,0.06)]',
        className,
      ].join(' ')}
    >
      {children}
    </section>
  )
}
