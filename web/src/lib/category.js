// Server menimpa icon_url dengan isi request, jadi nilainya selalu dikirim.
// Jenis tidak diubah agar transaksi lama tidak jadi berbeda jenis dengan kategorinya.
export const categoryUpdatePayload = (category, name, icon = category.icon_url) => ({
  name: name.trim(),
  type: category.type,
  icon_url: icon,
})
