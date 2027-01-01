const rupiah = new Intl.NumberFormat('id-ID', {
  style: 'currency',
  currency: 'IDR',
  minimumFractionDigits: 0,
  maximumFractionDigits: 2,
})
const plainNumber = new Intl.NumberFormat('id-ID', { maximumFractionDigits: 4 })
const shortDate = new Intl.DateTimeFormat('id-ID', { day: 'numeric', month: 'short', year: 'numeric' })
const dateTime = new Intl.DateTimeFormat('id-ID', { dateStyle: 'medium', timeStyle: 'short' })

export const formatRupiah = (value) => rupiah.format(Number(value) || 0)
export const formatDate = (value) => shortDate.format(new Date(value))
export const formatDateTime = (value) => dateTime.format(new Date(value))

// amountToInput menghasilkan bentuk yang bisa dibaca kembali oleh parseAmount.
export const amountToInput = (value) => plainNumber.format(Number(value))

// parseAmount membaca format Indonesia: titik pemisah ribuan, koma desimal.
// Hasilnya string untuk API, atau null bila tidak valid.
export function parseAmount(input) {
  const text = String(input).replace(/^\s*rp\.?/i, '').replace(/\s/g, '')
  if (!/^(\d+|\d{1,3}(\.\d{3})+)(,\d{1,4})?$/.test(text)) return null

  const normalized = text.replace(/\./g, '').replace(',', '.')
  // Kolom database menampung paling banyak 15 digit bulat.
  const integerDigits = normalized.split('.')[0].replace(/^0+/, '').length
  return integerDigits <= 15 && Number(normalized) > 0 ? normalized : null
}

const pad = (n) => String(n).padStart(2, '0')

// toDateInput memakai tanggal lokal, bukan UTC.
export const toDateInput = (date) => `${date.getFullYear()}-${pad(date.getMonth() + 1)}-${pad(date.getDate())}`

// toTimestamp: hari ini memakai jam sekarang, tanggal lain memakai tengah hari
// lokal agar tanggalnya tidak bergeser di zona waktu lain.
export function toTimestamp(dateInput, now = new Date()) {
  if (dateInput === toDateInput(now)) return now.toISOString()
  const [year, month, day] = dateInput.split('-').map(Number)
  return new Date(year, month - 1, day, 12).toISOString()
}

export const PERIODS = [
  { value: '30d', label: '30 hari terakhir' },
  { value: 'month', label: 'Bulan ini' },
  { value: 'last-month', label: 'Bulan lalu' },
]

export function periodRange(period, now = new Date()) {
  const year = now.getFullYear()
  const month = now.getMonth()
  const day = now.getDate()
  const endOfToday = new Date(year, month, day, 23, 59, 59, 999)

  if (period === 'month') return { start: new Date(year, month, 1), end: endOfToday }
  if (period === 'last-month') {
    return { start: new Date(year, month - 1, 1), end: new Date(year, month, 0, 23, 59, 59, 999) }
  }
  return { start: new Date(year, month, day - 29), end: endOfToday }
}

// fillTrend menambahkan hari tanpa pengeluaran supaya grafiknya berurutan.
// Tanggal dari server yang ada di luar rentang lokal tetap ikut ditampilkan.
export function fillTrend(rows, { start, end }) {
  const totals = new Map()
  for (let d = new Date(start); d <= end; d.setDate(d.getDate() + 1)) {
    totals.set(toDateInput(d), 0)
  }
  for (const row of rows) totals.set(row.date, Number(row.total_amount))

  return [...totals]
    .sort(([a], [b]) => a.localeCompare(b))
    .map(([date, total]) => ({ date, total }))
}
