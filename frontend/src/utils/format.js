export function formatDate(value) {
  if (!value) return '-'
  return new Intl.DateTimeFormat('id-ID', {
    day: '2-digit',
    month: 'short',
    year: 'numeric',
  }).format(new Date(value))
}

export function compactNumber(value) {
  return new Intl.NumberFormat('id-ID').format(value ?? 0)
}

