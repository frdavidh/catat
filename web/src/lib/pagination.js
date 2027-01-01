// API tidak mengirim jumlah total. Halaman yang penuh dianggap masih punya
// lanjutan; bila ternyata kosong, kembali ke halaman sebelumnya.
export async function loadPage(fetchPage, page, size) {
  const rows = await fetchPage(page, size)
  if (rows.length === 0 && page > 1) {
    const previous = await loadPage(fetchPage, page - 1, size)
    return { ...previous, hasNext: false }
  }
  return { rows, page, hasNext: rows.length === size }
}
