const rupiah = new Intl.NumberFormat('id-ID', {
  style: 'currency',
  currency: 'IDR',
  minimumFractionDigits: 0,
  maximumFractionDigits: 2,
})
const plainNumber = new Intl.NumberFormat('id-ID', { maximumFractionDigits: 4 })
const shortDate = new Intl.DateTimeFormat('id-ID', { day: 'numeric', month: 'short', year: 'numeric' })
const dateTime = new Intl.DateTimeFormat('id-ID', { dateStyle: 'medium', timeStyle: 'short' })

// "YYYY-MM-DD" dibaca sebagai tanggal lokal. new Date() membacanya sebagai tengah
// malam UTC, yang di barat UTC masih hari sebelumnya.
function toDate(value) {
  const parts = /^(\d{4})-(\d{2})-(\d{2})$/.exec(value)
  return parts ? new Date(parts[1], parts[2] - 1, parts[3]) : new Date(value)
}

export const formatRupiah = (value) => rupiah.format(Number(value) || 0)
export const formatDate = (value) => shortDate.format(toDate(value))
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

// browserTimeZone mengembalikan nama zona IANA, atau undefined bila browser tidak
// bisa menentukannya (server lalu memakai UTC).
export function browserTimeZone() {
  const zone = Intl.DateTimeFormat().resolvedOptions().timeZone
  const named = zone === 'UTC' || (zone?.includes('/') && zone !== 'Etc/Unknown')
  return named ? zone : undefined
}

export const PERIODS = [
  { value: '7d', short: '7H', label: '7 hari terakhir' },
  { value: '30d', short: '30H', label: '30 hari terakhir' },
  { value: 'month', short: 'Bulan', label: 'Bulan ini' },
  { value: 'last-month', short: 'Bln lalu', label: 'Bulan lalu' },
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
  const days = period === '7d' ? 7 : 30
  return { start: new Date(year, month, day - (days - 1)), end: endOfToday }
}

// Rentang yang mencakup semua transaksi, untuk total sepanjang waktu.
export const ALL_TIME = { start_date: '1900-01-01', end_date: '9999-12-31' }

// rangeQuery mengirim tanggal tanpa jam; server menghitung awal dan akhir harinya
// menurut zona waktu pengguna.
export const rangeQuery = ({ start, end }) => ({ start_date: toDateInput(start), end_date: toDateInput(end) })

// fillTrend menambahkan hari tanpa pengeluaran supaya grafiknya berurutan.
// Tanggal di luar rentang (bila server terpaksa memakai UTC) tetap ditampilkan.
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

const dayMonth = new Intl.DateTimeFormat('id-ID', { day: 'numeric', month: 'short' })
const weekday = new Intl.DateTimeFormat('id-ID', { weekday: 'long', day: 'numeric', month: 'long' })
const monthYear = new Intl.DateTimeFormat('id-ID', { month: 'long', year: 'numeric' })

export const formatDayMonth = (value) => dayMonth.format(toDate(value))
export const formatMonthYear = (value) => monthYear.format(toDate(value))

function relativeDay(value, now) {
  const day = toDateInput(toDate(value))
  if (day === toDateInput(now)) return 'Hari ini'
  const yesterday = new Date(now.getFullYear(), now.getMonth(), now.getDate() - 1)
  return day === toDateInput(yesterday) ? 'Kemarin' : null
}

export const shortDayLabel = (value, now = new Date()) => relativeDay(value, now) ?? formatDayMonth(value)
export const longDayLabel = (value, now = new Date()) => relativeDay(value, now) ?? weekday.format(toDate(value))

export function greeting(hour) {
  if (hour < 12) return 'Pagi'
  if (hour < 17) return 'Siang'
  if (hour < 20) return 'Sore'
  return 'Malam'
}

export function compactRupiah(value) {
  const amount = Number(value) || 0
  if (amount >= 1000000) return `Rp${(amount / 1000000).toFixed(1)}jt`
  if (amount >= 1000) return `Rp${(amount / 1000).toFixed(0)}rb`
  return formatRupiah(amount)
}

// groupAmount memberi pemisah ribuan saat mengetik. Titik dianggap pemisah
// ribuan dan koma sebagai desimal; validasinya tetap di parseAmount.
export function groupAmount(input) {
  const [whole, ...rest] = String(input).replace(/[^\d,]/g, '').split(',')
  const grouped = whole.replace(/\B(?=(\d{3})+(?!\d))/g, '.')
  return rest.length ? `${grouped},${rest.join('').slice(0, 4)}` : grouped
}
