# Catat API

API Go untuk pencatatan keuangan pribadi.

## Environment variable tambahan

| Env | Default | Keterangan |
| --- | --- | --- |
| `TRUSTED_PROXIES` | kosong | IP atau CIDR proxy, dipisah koma. Kosong berarti header IP klien diabaikan. |

## Di belakang proxy atau load balancer

Rate limit dihitung per IP klien. Tanpa `TRUSTED_PROXIES`,
IP yang terlihat adalah IP proxy, sehingga semua pengunjung berbagi satu jatah
(termasuk rate limit global 100 request per menit).

- Isi `TRUSTED_PROXIES` dengan CIDR tempat proxy berada (untuk AWS ALB: CIDR
  subnet ALB). Jangan memakai `0.0.0.0/0`, karena klien bisa memalsukan IP.
- Proxy harus menambahkan IP klien ke `X-Forwarded-For`. `X-Real-IP` tidak dipakai.

## Login Google dari frontend

- Panggil `GET /users/google/login` dengan `credentials: 'include'`, lalu arahkan
  browser ke `auth_url`. Tanpa itu cookie `oauth_state` tidak tersimpan dan
  callback ditolak.
- Setelah login, browser diarahkan ke
  `FRONTEND_URL/auth/callback#access_token=<jwt>` (di URL fragment).
- Bila gagal: `FRONTEND_URL/auth/callback?error=<pesan>`.
