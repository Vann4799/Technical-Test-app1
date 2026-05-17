function normalizeValue(value) {
  if (value === null || value === undefined) return ''
  return String(value)
}

function escapeHtml(value) {
  return normalizeValue(value)
    .replaceAll('&', '&amp;')
    .replaceAll('<', '&lt;')
    .replaceAll('>', '&gt;')
    .replaceAll('"', '&quot;')
    .replaceAll("'", '&#039;')
}

function escapeCsv(value) {
  const text = normalizeValue(value)
  if (!/[",\n\r]/.test(text)) return text
  return `"${text.replaceAll('"', '""')}"`
}

function downloadBlob(content, filename, type) {
  const blob = new Blob([content], { type })
  const url = URL.createObjectURL(blob)
  const link = document.createElement('a')
  link.href = url
  link.download = filename
  document.body.appendChild(link)
  link.click()
  link.remove()
  URL.revokeObjectURL(url)
}

function buildTableHtml({ title, rows, columns }) {
  const headers = columns.map((column) => `<th>${escapeHtml(column.header)}</th>`).join('')
  const body = rows
    .map((row) => {
      const cells = columns.map((column) => `<td>${escapeHtml(column.accessor(row))}</td>`).join('')
      return `<tr>${cells}</tr>`
    })
    .join('')

  return `<!doctype html>
<html>
  <head>
    <meta charset="utf-8" />
    <title>${escapeHtml(title)}</title>
    <style>
      body { font-family: Arial, sans-serif; color: #111827; padding: 24px; }
      h1 { font-size: 20px; margin: 0 0 16px; }
      table { width: 100%; border-collapse: collapse; font-size: 12px; }
      th, td { border: 1px solid #d1d5db; padding: 8px; text-align: left; vertical-align: top; }
      th { background: #f3f4f6; font-weight: 700; }
      tr:nth-child(even) td { background: #fafafa; }
    </style>
  </head>
  <body>
    <h1>${escapeHtml(title)}</h1>
    <table>
      <thead><tr>${headers}</tr></thead>
      <tbody>${body}</tbody>
    </table>
  </body>
</html>`
}

function escapePdfText(value) {
  return normalizeValue(value)
    .replace(/[^\x20-\x7E]/g, '?')
    .replaceAll('\\', '\\\\')
    .replaceAll('(', '\\(')
    .replaceAll(')', '\\)')
}

function buildPdf({ title, rows, columns }) {
  const page = { width: 1191, height: 842, margin: 34 }
  const tableWidth = page.width - page.margin * 2
  const tableColumns = withNumberColumn(columns)
  const widths = resolvePdfColumnWidths(tableColumns, tableWidth)
  const pages = []
  let content = ''
  let y = 0

  function add(command) {
    content += `${command}\n`
  }

  function text(x, yPosition, value, size = 8.8, font = 'F1') {
    add(`BT /${font} ${size} Tf ${x.toFixed(2)} ${yPosition.toFixed(2)} Td (${escapePdfText(value)}) Tj ET`)
  }

  function rect(x, yPosition, width, height, fill = null, stroke = '0.82 0.82 0.82') {
    if (fill) {
      add(`q ${fill} rg ${x.toFixed(2)} ${yPosition.toFixed(2)} ${width.toFixed(2)} ${height.toFixed(2)} re f Q`)
    }
    add(`q ${stroke} RG 0.45 w ${x.toFixed(2)} ${yPosition.toFixed(2)} ${width.toFixed(2)} ${height.toFixed(2)} re S Q`)
  }

  function line(x1, y1, x2, y2, stroke = '0.84 0.86 0.90') {
    add(`q ${stroke} RG 0.45 w ${x1.toFixed(2)} ${y1.toFixed(2)} m ${x2.toFixed(2)} ${y2.toFixed(2)} l S Q`)
  }

  function startPage() {
    if (content) pages.push(content)
    content = ''
    text(page.margin, page.height - 38, title, 18, 'F2')
    text(page.margin, page.height - 58, `Generated: ${new Date().toLocaleString('id-ID')}`, 9)
    y = page.height - 92
    drawHeader()
  }

  function drawHeader() {
    const headerHeight = 32
    rect(page.margin, y - headerHeight, tableWidth, headerHeight, '0.91 0.92 0.94', '0.62 0.65 0.70')
    let x = page.margin
    tableColumns.forEach((column, index) => {
      wrapCell(column.header, widths[index], 8.2, 2).forEach((headerLine, lineIndex) => {
        text(x + 5, y - 13 - lineIndex * 10, headerLine.toUpperCase(), 8.2, 'F2')
      })
      x += widths[index]
      if (index < tableColumns.length - 1) {
        line(x, y - headerHeight, x, y, '0.72 0.75 0.80')
      }
    })
    y -= headerHeight
  }

  startPage()
  rows.forEach((row, rowIndex) => {
    const values = tableColumns.map((column, columnIndex) =>
      columnIndex === 0 ? String(rowIndex + 1) : normalizeValue(column.accessor(row)),
    )
    const wrapped = values.map((value, index) => wrapCell(value, widths[index], 8.4, 2))
    const maxLines = Math.max(...wrapped.map((lines) => lines.length))
    const rowHeight = Math.max(32, maxLines * 11 + 12)

    if (y - rowHeight < page.margin) {
      startPage()
    }

    let x = page.margin
    const fill = rowIndex % 2 === 0 ? '1 1 1' : '0.98 0.98 0.99'
    rect(page.margin, y - rowHeight, tableWidth, rowHeight, fill, '0.84 0.86 0.90')
    tableColumns.forEach((_, columnIndex) => {
      wrapped[columnIndex].forEach((line, lineIndex) => {
        text(x + 5, y - 14 - lineIndex * 11, line, 8.4)
      })
      x += widths[columnIndex]
      if (columnIndex < tableColumns.length - 1) {
        line(x, y - rowHeight, x, y)
      }
    })
    y -= rowHeight
  })
  pages.push(content)

  const objects = []
  const addObject = (content) => {
    objects.push(content)
    return objects.length
  }

  const catalogId = addObject('<< /Type /Catalog /Pages 2 0 R >>')
  const pagesId = addObject('')
  const fontId = addObject('<< /Type /Font /Subtype /Type1 /BaseFont /Courier >>')
  const boldFontId = addObject('<< /Type /Font /Subtype /Type1 /BaseFont /Courier-Bold >>')
  const pageIds = []

  pages.forEach((stream) => {
    const contentId = addObject(`<< /Length ${stream.length} >>\nstream\n${stream}\nendstream`)
    const pageId = addObject(
      `<< /Type /Page /Parent ${pagesId} 0 R /MediaBox [0 0 ${page.width} ${page.height}] /Resources << /Font << /F1 ${fontId} 0 R /F2 ${boldFontId} 0 R >> >> /Contents ${contentId} 0 R >>`,
    )
    pageIds.push(pageId)
  })

  objects[pagesId - 1] = `<< /Type /Pages /Kids [${pageIds.map((id) => `${id} 0 R`).join(' ')}] /Count ${pageIds.length} >>`

  let pdf = '%PDF-1.4\n'
  const offsets = [0]
  objects.forEach((object, index) => {
    offsets.push(pdf.length)
    pdf += `${index + 1} 0 obj\n${object}\nendobj\n`
  })

  const xrefOffset = pdf.length
  pdf += `xref\n0 ${objects.length + 1}\n0000000000 65535 f \n`
  offsets.slice(1).forEach((offset) => {
    pdf += `${String(offset).padStart(10, '0')} 00000 n \n`
  })
  pdf += `trailer\n<< /Size ${objects.length + 1} /Root ${catalogId} 0 R >>\nstartxref\n${xrefOffset}\n%%EOF`
  return pdf
}

function withNumberColumn(columns) {
  return [{ header: 'No', accessor: () => '' }, ...columns]
}

function resolvePdfColumnWidths(columns, tableWidth) {
  const preferred = {
    No: 30,
    ID: 42,
    NIM: 82,
    Nama: 120,
    Umur: 46,
    'Tanggal Lahir': 92,
    Jurusan: 142,
    Fakultas: 126,
    Jenjang: 54,
    Email: 132,
    Alamat: 170,
    'Nama Jurusan': 180,
    Dibuat: 112,
  }
  const widths = columns.map((column) => preferred[column.header] ?? 86)
  const total = widths.reduce((sum, width) => sum + width, 0)
  const scale = tableWidth / total
  return widths.map((width) => Math.max(28, width * scale))
}

function wrapCell(value, width, fontSize, maxLines) {
  const source = normalizeValue(value).replace(/\s+/g, ' ').trim()
  const maxChars = Math.max(3, Math.floor((width - 8) / (fontSize * 0.6)))
  if (!source) return ['']
  const words = source.split(' ')
  const lines = []
  let current = ''

  words.forEach((word) => {
    if (word.length > maxChars) {
      if (current) {
        lines.push(current)
        current = ''
      }
      for (let index = 0; index < word.length; index += maxChars) {
        lines.push(word.slice(index, index + maxChars))
      }
      return
    }
    const candidate = current ? `${current} ${word}` : word
    if (candidate.length > maxChars) {
      lines.push(current)
      current = word
      return
    }
    current = candidate
  })

  if (current) lines.push(current)
  const visibleLines = lines.slice(0, maxLines)
  if (lines.length > maxLines) {
    const lastIndex = visibleLines.length - 1
    visibleLines[lastIndex] = `${visibleLines[lastIndex].slice(0, Math.max(0, maxChars - 3))}...`
  }
  return visibleLines
}

export function exportRows({ format, rows, columns, filename, title }) {
  const safeRows = rows ?? []

  if (format === 'json') {
    const payload = safeRows.map((row) =>
      Object.fromEntries(columns.map((column) => [column.header, normalizeValue(column.accessor(row))])),
    )
    downloadBlob(JSON.stringify(payload, null, 2), `${filename}.json`, 'application/json;charset=utf-8')
    return
  }

  if (format === 'csv') {
    const header = columns.map((column) => escapeCsv(column.header)).join(',')
    const body = safeRows
      .map((row) => columns.map((column) => escapeCsv(column.accessor(row))).join(','))
      .join('\n')
    downloadBlob(`\ufeff${header}\n${body}`, `${filename}.csv`, 'text/csv;charset=utf-8')
    return
  }

  const html = buildTableHtml({ title, rows: safeRows, columns })

  if (format === 'excel') {
    downloadBlob(`\ufeff${html}`, `${filename}.xls`, 'application/vnd.ms-excel;charset=utf-8')
    return
  }

  if (format === 'pdf') {
    downloadBlob(buildPdf({ title, rows: safeRows, columns }), `${filename}.pdf`, 'application/pdf')
  }
}

export function exportMappedRows({ format, rows = [], filename, title }) {
  const keys = orderExportKeys(rows.length ? Object.keys(rows[0]) : [])
  exportRows({
    format,
    rows,
    filename,
    title,
    columns: keys.map((key) => ({
      header: key,
      accessor: (row) => row[key],
    })),
  })
}

function orderExportKeys(keys) {
  const preferredOrder = [
    'ID',
    'NIM',
    'Nama',
    'Umur',
    'Tanggal Lahir',
    'Nama Jurusan',
    'Jurusan',
    'Fakultas',
    'Jenjang',
    'Email',
    'Alamat',
    'Dibuat',
  ]
  return [
    ...preferredOrder.filter((key) => keys.includes(key)),
    ...keys.filter((key) => !preferredOrder.includes(key)).sort(),
  ]
}
