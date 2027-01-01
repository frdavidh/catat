// Server menimpa icon_url dengan isi request, jadi nilai lama harus dikirim ulang.
// Jenis tidak diubah agar transaksi lama tidak jadi berbeda jenis dengan kategorinya.
export const categoryUpdatePayload = (category, name) => ({
  name: name.trim(),
  type: category.type,
  icon_url: category.icon_url,
})
