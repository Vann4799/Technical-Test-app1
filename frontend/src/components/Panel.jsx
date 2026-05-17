export function Panel({ children, className = '' }) {
  return (
    <section
      className={[
        'silver-panel-glow rounded-xl border border-zinc-200/80 bg-white/90 backdrop-blur-sm',
        className,
      ].join(' ')}
    >
      {children}
    </section>
  )
}
