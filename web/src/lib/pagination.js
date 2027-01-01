// API tidak mengirim jumlah total. Halaman yang penuh dianggap masih punya
// lanjutan. loadPages mengambil halaman 1 sampai count dan menggabungkannya.
export async function loadPages(fetchPage, count, size) {
  const rows = new Map()
  let pages = 0
  let hasMore = true
  while (hasMore && pages < count) {
    const batch = await fetchPage(pages + 1, size)
    pages += 1
    // Data yang bergeser antar halaman tidak boleh tampil dua kali.
    for (const row of batch) rows.set(row.id, row)
    hasMore = batch.length === size
  }
  return { rows: [...rows.values()], pages, hasMore }
}

// countAll menghitung baris sampai paling banyak maxPages halaman. more berarti
// jumlah sebenarnya lebih besar dari count.
export async function countAll(fetchPage, size = 100, maxPages = 5) {
  const { rows, hasMore } = await loadPages(fetchPage, maxPages, size)
  return { count: rows.length, more: hasMore }
}
