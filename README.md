# Catat API

API Go untuk pencatatan keuangan pribadi.

Deploy ke VPS (Docker Compose dan Nginx): [docs/deployment-vps.md](docs/deployment-vps.md).
Workflow EKS di `.github/workflows/deploy.yml` sudah tidak jalan otomatis;
folder `eks/` disimpan sebagai arsip.

## Environment variable tambahan

| Env | Default | Keterangan |
| --- | --- | --- |
| `DEMO_MODE` | `false` | `true` mengaktifkan `POST /users/demo`. |
| `DEMO_MAX_ACTIVE_ACCOUNTS` | `200` | Batas akun demo aktif, berlaku untuk semua replika. `0` memakai default. |
| `DEMO_MAX_ACCOUNTS_PER_IP` | `10` | Batas akun demo per IP (IPv6 per /64) dalam 24 jam. `0` memakai default. |
| `TRUSTED_PROXIES` | kosong | IP atau CIDR proxy, dipisah koma. Kosong berarti header IP klien diabaikan. |

## Di belakang proxy atau load balancer

Rate limit dan batas akun demo dihitung per IP klien. Tanpa `TRUSTED_PROXIES`,
IP yang terlihat adalah IP proxy, sehingga semua pengunjung berbagi satu jatah
(termasuk rate limit global 100 request per menit).

- Isi `TRUSTED_PROXIES` dengan alamat proxy sebagaimana terlihat oleh API.
  Jangan memakai `0.0.0.0/0`, karena klien bisa memalsukan IP.
- Proxy harus menaruh IP klien di `X-Forwarded-For`. `X-Real-IP` tidak dipakai.
- Di susunan produksi (`docker-compose.prod.yml`) nilainya sudah diatur ke
  gateway jaringan compose.

## Zona waktu

`GET /dashboard`, `/dashboard/expenses-by-category`, dan
`/dashboard/daily-expense-trend` menerima `tz` berisi nama zona IANA (misalnya
`Asia/Jayapura`). Kosong berarti `UTC`, nama tidak valid dijawab `400`.

- `start_date`/`end_date` berformat `YYYY-MM-DD` berarti seluruh hari itu di zona
  `tz`. Nilai RFC3339 dipakai apa adanya.
- Tanpa tanggal, rentangnya 30 hari terakhir sampai akhir hari ini di zona `tz`.
- Tren harian dikelompokkan per tanggal di zona `tz`.

Image Docker memasang paket `tzdata` (binary juga membawa cadangannya). Database
harus mengenal nama zona yang sama, jadi perbarui keduanya secara berkala.

## Mode demo

Butuh migrasi `000002` (`make migrateup`).

`POST /users/demo?tz=<zona IANA>`, tanpa body dan tanpa login (`tz` opsional,
menentukan tanggal data contoh):

```json
{
  "access_token": "<jwt>",
  "token_type": "Bearer",
  "expires_at": "2027-01-02T10:00:00Z"
}
```

| Status | Arti |
| --- | --- |
| `201` | Akun dibuat. |
| `400` | `tz` tidak valid. |
| `404` | Mode demo mati. |
| `429` | Batas akun demo per IP, atau rate limit global. |
| `503` | Akun demo aktif sudah penuh. |
| `500` | Gagal membuat akun. |

Error berbentuk `{"error": "..."}`.

- Setiap panggilan membuat akun baru. Simpan token di sisi klien dan pakai ulang
  sampai `expires_at`.
- Akun berisi kategori default dan transaksi contoh sekitar 60 hari terakhir,
  selalu ber-role `USER`.
- Akun kedaluwarsa setelah 24 jam, lalu dihapus beserta kategori dan
  transaksinya (pengecekan saat server start dan tiap 10 menit). Pembersihan
  tetap berjalan walau `DEMO_MODE` dimatikan.

## Login Google dari frontend

- Panggil `GET /users/google/login` dengan `credentials: 'include'`, lalu arahkan
  browser ke `auth_url`. Tanpa itu cookie `oauth_state` tidak tersimpan dan
  callback ditolak.
- Setelah login, browser diarahkan ke
  `FRONTEND_URL/auth/callback#access_token=<jwt>` (di URL fragment).
- Bila gagal: `FRONTEND_URL/auth/callback?error=<pesan>`.

## Frontend (`web/`)

Vue 3 + Vite. Butuh Node `^20.19.0` atau `>=22.12.0`.

```sh
cd web && npm install
make dev            # dari root: http://localhost:5173
cd web && npm test  # tes logika
cd web && npm run build
```

API dijalankan terpisah (`make server`) dengan `SERVER_ADDRESS=localhost:3000`,
`FRONTEND_URL=http://localhost:5173`, dan bila perlu `DEMO_MODE=true`. Buka
keduanya lewat `localhost`, jangan dicampur dengan `127.0.0.1`, karena cookie
login Google dan CORS bergantung pada nama host.

| Env (saat build) | Default | Keterangan |
| --- | --- | --- |
| `VITE_API_URL` | `http://localhost:3000` | Alamat API. Wajib diisi untuk build produksi. |

### Hosting

Di produksi, web dan API berada di satu domain: web di `/`, API di `/api`
(Nginx membuang awalan `/api`), dan web dibangun dengan `VITE_API_URL=/api`.
Detailnya di [docs/deployment-vps.md](docs/deployment-vps.md) dan
`deploy/nginx/catat.conf`.
