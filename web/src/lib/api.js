export class ApiError extends Error {
  constructor(status, message) {
    super(message)
    this.name = 'ApiError'
    this.status = status
  }
}

const sentence = (text) => text.charAt(0).toUpperCase() + text.slice(1) + '.'

// Pesan server sebagian berbahasa Inggris, jadi diterjemahkan berdasarkan status.
export function errorMessage(status, data) {
  if (status === 429 && data?.retry_after) {
    return `Terlalu banyak permintaan. Coba lagi dalam ${data.retry_after} detik.`
  }
  // Pesan ber-code (isian dan kuota) sudah berbahasa Indonesia.
  if (data?.code && data.error) return sentence(data.error)
  // Batas akun demo: server sudah mengirim pesan berbahasa Indonesia.
  if ((status === 429 || status === 503) && data?.error) return sentence(data.error)
  // 413 dan 429 tanpa isi berasal dari Nginx.
  if (status === 413) return 'Isian terlalu besar untuk dikirim.'
  if (status === 429) return 'Terlalu banyak permintaan. Tunggu sebentar lalu coba lagi.'
  if (status === 400 && data?.error === 'invalid category_id') {
    return 'Kategori tidak bisa dipakai. Pilih kategori lain.'
  }
  if (status === 400) return 'Data tidak valid. Periksa kembali isian.'
  if (status === 401) return 'Sesi berakhir. Silakan masuk lagi.'
  if (status === 403) return 'Anda tidak punya akses.'
  if (status === 404) return 'Data tidak ditemukan.'
  if (status === 409) return 'Data sudah ada.'
  return 'Terjadi kesalahan di server. Coba lagi nanti.'
}

export function createApi({ baseUrl, session, fetch, onUnauthorized, timeZone = () => undefined }) {
  const root = baseUrl.replace(/\/+$/, '')

  async function request(method, path, { body, query, auth = true, credentials } = {}) {
    const headers = {}
    let token = null
    if (auth) {
      token = session.token()
      if (!token) {
        onUnauthorized()
        throw new ApiError(401, errorMessage(401))
      }
      headers.Authorization = `Bearer ${token}`
    }
    if (body) headers['Content-Type'] = 'application/json'

    const url = root + path + (query ? `?${new URLSearchParams(query)}` : '')

    let response
    try {
      response = await fetch(url, {
        method,
        headers,
        body: body ? JSON.stringify(body) : undefined,
        credentials,
      })
    } catch {
      throw new ApiError(0, 'Tidak dapat menghubungi server. Periksa koneksi lalu coba lagi.')
    }

    const data = await response.json().catch(() => null)
    if (response.ok) return data

    if (response.status === 401 && auth) {
      session.expire(token)
      onUnauthorized()
    }
    throw new ApiError(response.status, errorMessage(response.status, data))
  }

  // Tanpa zona, server menghitung tanggal dalam UTC.
  const zoned = (query) => {
    const zone = timeZone()
    return zone ? { ...query, tz: zone } : query
  }

  // Server mengirim null untuk daftar kosong.
  const list = async (path, query) => (await request('GET', path, { query })) ?? []

  return {
    // credentials wajib agar cookie state OAuth tersimpan.
    googleLogin: () => request('GET', '/users/google/login', { auth: false, credentials: 'include' }),
    createDemo: () => request('POST', '/users/demo', { auth: false, query: zoned() }),

    user: () => request('GET', '/user'),
    quota: () => request('GET', '/user/quota'),

    balance: () => request('GET', '/dashboard/balance'),
    summary: (range) => request('GET', '/dashboard', { query: zoned(range) }),
    expensesByCategory: (range) => list('/dashboard/expenses-by-category', zoned(range)),
    dailyTrend: (range) => list('/dashboard/daily-expense-trend', zoned(range)),

    transactions: (page, size) => list('/transaction', { page_id: page, page_size: size }),
    createTransaction: (body) => request('POST', '/transactions', { body }),
    updateTransaction: (id, body) => request('PUT', `/transactions/${id}`, { body }),
    deleteTransaction: (id) => request('DELETE', `/transactions/${id}`),

    categories: (type) => list('/categories', { type }),
    createCategory: (body) => request('POST', '/categories', { body }),
    updateCategory: (id, body) => request('PUT', `/categories/${id}`, { body }),
    deleteCategory: (id) => request('DELETE', `/categories/${id}`),

    adminStats: () => request('GET', '/admin/stats'),
    adminUsers: ({ page, limit, search }) =>
      request('GET', '/admin/users', { query: { page, limit, ...(search && { search }) } }),
    updateUserRole: (id, role) => request('PUT', `/admin/users/${id}/role`, { body: { role } }),
    deleteUser: (id) => request('DELETE', `/admin/users/${id}`),
  }
}
