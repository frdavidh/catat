# Deploy ke VPS

Satu domain untuk semuanya. Contoh di sini memakai `catat.franklidavidh.id`.

```
Internet ── 443 ──> Nginx (host) ──┬── /      file statis dari /var/www/catat/current
                                   └── /api/  127.0.0.1:3000 ──> container api ──> container postgres
```

| Berkas | Fungsi |
| --- | --- |
| `docker-compose.prod.yml` | API dan Postgres. Hanya API yang membuka port, dan hanya di `127.0.0.1`. |
| `deploy/env.production.example` | Contoh `.env`. |
| `deploy/nginx/catat.conf` | Config Nginx. |
| `deploy/build-web.sh` | Build dan publikasi web. |
| `deploy/backup.sh` | Backup database. |

Perintah dijalankan sebagai user biasa yang punya `sudo`, dari `/opt/catat`,
kecuali disebut lain.

Urutan bila memindahkan aplikasi yang sudah berjalan: baca dulu bagian
[Memindahkan data lama](#memindahkan-data-lama), karena DNS sebaiknya baru
dipindah setelah data siap.

## 1. Prasyarat

- VPS Ubuntu 24.04 LTS (paket Nginx-nya versi 1.24).
- CPU **amd64** (x86_64) atau **arm64**; cek dengan `dpkg --print-architecture`.
  `Dockerfile` mengikuti arsitektur build (`TARGETARCH`), mengunduh binary
  `migrate` yang sesuai, dan memverifikasi SHA-256-nya. Arsitektur lain, atau
  checksum yang tidak cocok, menghentikan build.
- Record DNS `A` domain menunjuk ke IP VPS. Tambahkan `AAAA` hanya bila IPv6 VPS
  sudah berfungsi. Bila memindahkan aplikasi yang sedang berjalan, ubah DNS
  saat langkah 8, bukan sekarang.
- **Docker Engine 28 atau lebih baru** beserta plugin Compose dan Buildx, dari
  [repositori resmi Docker](https://docs.docker.com/engine/install/ubuntu/).
  Pada versi lebih lama, port yang terikat ke `127.0.0.1` bisa dijangkau mesin
  lain di segmen jaringan yang sama.
- Image Go dan web dibangun di server. Bila RAM kecil dan build mati di tengah
  jalan, tambahkan swap.

```sh
sudo apt update
sudo apt install -y git nginx certbot
# Pasang Docker mengikuti tautan di atas, lalu:
sudo usermod -aG docker "$USER"    # logout lalu login lagi
docker version --format '{{.Server.Version}}'
docker compose version
```

Anggota grup `docker` setara dengan root. Beri hanya kepada user yang memang
mengurus server.

## 2. Firewall

```sh
sudo ufw allow OpenSSH      # lakukan sebelum enable, agar SSH tidak terputus
sudo ufw allow 80/tcp
sudo ufw allow 443/tcp
sudo ufw enable
sudo ufw status
```

Bila SSH memakai port lain, izinkan port itu. Docker melewati aturan ufw untuk
port yang ia publikasikan, jadi yang menjaga API dan database adalah compose
produksi: database tanpa port, API hanya di `127.0.0.1`. Karena itu jangan
menjalankan `docker-compose.yml` (development) di server. Bila penyedia VPS
punya firewall sendiri, buka port yang sama di sana.

## 3. Ambil kode

```sh
sudo install -d -o "$USER" -g "$USER" /opt/catat /var/www/catat /var/backups/catat
git clone <URL_REPO> /opt/catat
cd /opt/catat
```

Repo privat memerlukan deploy key atau token. File deploy harus sudah ada di
branch yang di-checkout (`main` setelah branch web di-merge).

## 4. Google OAuth console

Di [Google Cloud Console](https://console.cloud.google.com/), bagian
**Google Auth Platform** (dulu "OAuth consent screen" dan "Credentials"):

1. Isi **Branding**: nama aplikasi, email dukungan, domain `franklidavidh.id`.
2. **Audience**: tipe *External*. Selama status masih *Testing*, hanya test user
   terdaftar yang bisa login; terbitkan (*In production*) agar semua orang bisa.
3. **Data access**: scope `userinfo.email` dan `userinfo.profile`.
4. **Clients**: buat atau ubah client tipe *Web application*, tambahkan
   **Authorized redirect URI** persis seperti ini:

   ```
   https://catat.franklidavidh.id/api/users/google/callback
   ```

5. Catat Client ID dan Client Secret untuk `.env`.

Redirect URI lama (`https://api.franklidavidh.id/users/google/callback`) biarkan
dulu sampai pindahan selesai, lalu hapus.

## 5. File `.env`

```sh
cd /opt/catat
cp deploy/env.production.example .env
chmod 600 .env
openssl rand -hex 32     # untuk POSTGRES_PASSWORD
openssl rand -hex 32     # untuk TOKEN_SYMMETRIC_KEY
nano .env
```

| Env | Wajib | Isi |
| --- | --- | --- |
| `COMPOSE_FILE` | ya | Biarkan `docker-compose.prod.yml`. |
| `APP_URL` | ya | `https://<domain>`, tanpa `/` di akhir. |
| `POSTGRES_PASSWORD` | ya | Hasil `openssl rand -hex 32`. |
| `TOKEN_SYMMETRIC_KEY` | ya | Hasil `openssl rand -hex 32`. Mengganti nilainya membuat semua user login ulang. |
| `GOOGLE_OAUTH_CLIENT_ID` | ya | Dari langkah 4. |
| `GOOGLE_OAUTH_CLIENT_SECRET` | ya | Dari langkah 4. |
| `ACCESS_TOKEN_DURATION` | tidak | Default `24h`. |
| `DEMO_MODE` | tidak | Default `false`. |
| `DEMO_MAX_ACTIVE_ACCOUNTS`, `DEMO_MAX_ACCOUNTS_PER_IP` | tidak | Default `200` dan `10`. |
| `CATAT_VERSION` | tidak | Tag image API, dipakai untuk rollback. |
| `API_PORT` | tidak | Default `3000`. Samakan dengan config Nginx. |
| `CATAT_SUBNET`, `CATAT_GATEWAY` | tidak | Lihat di bawah. |

`POSTGRES_PASSWORD` hanya dipakai saat volume database pertama kali dibuat.
Mengubahnya di `.env` setelah itu membuat API gagal login; ubah dulu di
database (`ALTER USER catat PASSWORD '...'`), baru di `.env`.

**Proxy tepercaya.** Nginx di host masuk ke container lewat gateway jaringan
compose, jadi API melihatnya sebagai `172.30.57.1`. Compose sudah menetapkan
subnet itu dan mengisi `TRUSTED_PROXIES` dengan gateway tersebut; tidak perlu
diatur. Bila subnetnya bentrok dengan jaringan lain, ganti `CATAT_SUBNET` dan
`CATAT_GATEWAY` bersamaan.

## 6. Jalankan API dan database

```sh
cd /opt/catat
sed -i "s/^CATAT_VERSION=.*/CATAT_VERSION=$(git rev-parse --short HEAD)/" .env
docker compose config --quiet    # gagal bila ada env wajib yang kosong
docker compose up -d --build --wait    # selesai setelah keduanya healthy
docker compose ps
curl -s http://127.0.0.1:3000/health
```

Tanpa `--wait`, `curl` bisa gagal hanya karena API belum selesai start. Bila
`--wait` gagal, lihat `docker compose logs api`.

**Migrasi** jalan otomatis setiap container API start (`start.sh`), sebelum
server menyala. Cek hasilnya:

```sh
docker compose logs api | head -20
docker compose exec postgres psql -U catat -d catat -c 'select version, dirty from schema_migrations'
```

## 7. Build web

```sh
cd /opt/catat
sh deploy/build-web.sh
```

Script membangun `web/` di dalam container Node dengan `VITE_API_URL=/api`, lalu
menaruhnya di `/var/www/catat/releases/<waktu>` dan mengarahkan
`/var/www/catat/current` ke sana. Server tidak perlu memasang Node.

## 8. HTTPS dan Nginx

Terbitkan sertifikat **sebelum** mengaktifkan config Catat (config itu butuh
file sertifikat). Site default Nginx melayani tantangannya dari `/var/www/html`.

```sh
sudo certbot certonly --webroot -w /var/www/html -d catat.franklidavidh.id \
  --deploy-hook "systemctl reload nginx"

sudo cp /opt/catat/deploy/nginx/catat.conf /etc/nginx/sites-available/catat
# Bila domain atau API_PORT berbeda, sunting SALINANNYA:
#   sudo nano /etc/nginx/sites-available/catat
sudo ln -s /etc/nginx/sites-available/catat /etc/nginx/sites-enabled/catat
sudo nginx -t && sudo systemctl reload nginx
sudo certbot renew --dry-run
```

Yang disunting selalu salinan di `/etc/nginx/sites-available/catat`, bukan
`/opt/catat/deploy/nginx/catat.conf`. Nginx tidak membaca file di repo, dan
perubahan di sana membuat `git pull` berikutnya gagal.

Bila ada CDN atau proxy lain di depan Nginx, IP yang terbaca adalah IP proxy
itu; atur modul `realip` Nginx dulu.

## 9. Periksa

```sh
curl -sI https://catat.franklidavidh.id/                 # 200, ada content-security-policy
curl -sI https://catat.franklidavidh.id/transaksi        # 200 (history mode)
curl -s  https://catat.franklidavidh.id/api/health       # {"message":"Catat API is running",...}
curl -s -o /dev/null -w '%{http_code}\n' https://catat.franklidavidh.id/api/swagger/index.html   # 404
```

Lalu di browser: login Google, tambah satu transaksi, buka dashboard. Dari
komputer lain, `http://<IP-VPS>:3000` dan port `5432` harus tidak bisa dibuka.

### IP asli klien

Rate limit dan batas akun demo bergantung pada IP klien yang benar. Membuka
situs saja tidak cukup untuk mengeceknya: halaman web dilayani Nginx tanpa
melewati API, dan healthcheck container menambah baris log dari `127.0.0.1`.
Kirim request yang mudah dicari, dari komputermu (bukan dari VPS):

```sh
curl -s https://catat.franklidavidh.id/api/cek-ip
curl -s -H 'X-Forwarded-For: 192.0.2.1' https://catat.franklidavidh.id/api/cek-ip-palsu
```

Keduanya menjawab 404, itu wajar. Lalu di VPS:

```sh
docker compose logs --since 5m api | grep cek-ip
sudo grep cek-ip /var/log/nginx/access.log
```

Kedua baris di log API harus berisi IP publik komputermu, sama dengan yang di
log Nginx. Bila yang muncul:

| IP di log API | Artinya |
| --- | --- |
| `172.30.57.1` (gateway) | `TRUSTED_PROXIES` dan gateway compose tidak cocok. |
| `192.0.2.1` | Header kiriman klien diteruskan: periksa baris `proxy_set_header X-Forwarded-For $remote_addr;`. |
| IP CDN atau proxy lain | Atur modul `realip` Nginx. |

## 10. Admin pertama

Tidak ada admin bawaan. Login sekali dengan Google, lalu jadikan akunmu admin
(ganti emailnya):

```sh
cd /opt/catat
docker compose exec postgres psql -U catat -d catat -c \
  "update users set role = 'ADMIN' where email = 'kamu@gmail.com' returning id, email, role"
```

Hasilnya harus satu baris. `UPDATE 0` berarti email itu belum pernah login.
Setelah itu **keluar dan masuk lagi**, karena role dibaca dari token. Admin
berikutnya bisa diangkat dari halaman `/admin/users`. Menurunkan role baru
berlaku setelah token lama kedaluwarsa (`ACCESS_TOKEN_DURATION`); menghapus
akun berlaku seketika.

## 11. DEMO_MODE

`DEMO_MODE=true` menambahkan akun demo tanpa login (`POST /api/users/demo`):
siapa pun bisa membuat akun sementara 24 jam. Pembatasnya:

| Pembatas | Nilai |
| --- | --- |
| Akun demo aktif (`DEMO_MAX_ACTIVE_ACCOUNTS`) | 200. Bila penuh, akun **tertua dihapus** beserta datanya; pemiliknya diarahkan ke halaman masuk. |
| Akun demo per IP per 24 jam (`DEMO_MAX_ACCOUNTS_PER_IP`) | 10. IPv6 dihitung per /64. |
| Transaksi per akun | Demo 300, Google 10.000. |
| Kategori per akun | Demo 30, Google 100. |
| Panjang isian | Deskripsi 500, nama 100, URL 2048 karakter. |
| Rate limit API | 100 request per menit per IP (IPv6 per /64). |
| Nginx, `/api/` | 10 request per detik per IP, lonjakan 40. |
| Nginx, pembuatan akun demo | 6 per menit per IP, lonjakan 5. |
| Ukuran body request | 8 KB. |

Kuota menghitung juga data yang sudah dihapus, karena tetap tersimpan. Angka
kuota dan panjang isian ada di `api/limits.go`.

Setelah mengubah `.env`:

```sh
docker compose up -d --wait api
```

Bila `false`, tombol "Coba akun demo" menampilkan "Mode demo tidak tersedia".

## 12. Backup dan restore

### Backup

```sh
sh /opt/catat/deploy/backup.sh      # ke /var/backups/catat, disimpan 14 hari
crontab -e
```

Tambahkan baris (setiap hari pukul 02.30 waktu server):

```
30 2 * * * sh /opt/catat/deploy/backup.sh >>$HOME/catat-backup.log 2>&1
```

Folder dan lama simpan bisa diubah dengan `BACKUP_DIR` dan `BACKUP_KEEP_DAYS`.
Backup yang hanya ada di VPS ikut hilang bila VPS hilang: salin berkala ke mesin
lain. Simpan juga salinan `.env` di tempat aman.

### Restore

Restore **menghapus isi database sekarang**. Buat backup dulu.

```sh
cd /opt/catat
FILE=/var/backups/catat/catat-YYYYMMDD-HHMMSS.dump
docker compose stop api
docker compose exec -T postgres dropdb -U catat --force catat
docker compose exec -T postgres createdb -U catat catat
docker compose exec -T postgres pg_restore -U catat -d catat --no-owner --no-acl --exit-on-error < "$FILE"
docker compose start api
```

Sesekali coba restore di mesin lain, agar ketahuan bila backupnya bermasalah.

## 13. Update

```sh
cd /opt/catat
sh deploy/backup.sh
grep '^CATAT_VERSION=' .env          # catat versi lama, untuk rollback
git pull --ff-only
sed -i "s/^CATAT_VERSION=.*/CATAT_VERSION=$(git rev-parse --short HEAD)/" .env
docker compose up -d --build --wait
sh deploy/build-web.sh
docker compose ps
curl -s http://127.0.0.1:3000/health
```

Ada jeda beberapa detik saat container API diganti. Bila `catat.conf` di repo
berubah, bandingkan dengan salinan yang aktif, salin ulang, lalu sunting lagi
**salinannya** bila sebelumnya domain atau port diubah:

```sh
diff /etc/nginx/sites-available/catat deploy/nginx/catat.conf
sudo cp /etc/nginx/sites-available/catat /etc/nginx/catat.conf.lama
sudo cp deploy/nginx/catat.conf /etc/nginx/sites-available/catat
sudo nginx -t && sudo systemctl reload nginx
```

Image dan rilis web lama menumpuk. Hapus yang sudah tidak diperlukan dengan
`docker image rm catat-api:<versi>` dan dengan menghapus folder di
`/var/www/catat/releases`.

## 14. Rollback

### Web

```sh
ls /var/www/catat/releases
ln -sfn /var/www/catat/releases/<rilis-lama> /var/www/catat/current.new
mv -Tf /var/www/catat/current.new /var/www/catat/current
```

### API

Cek dulu apakah rilis baru menambah migrasi:

```sh
git diff --stat <versi-lama> <versi-baru> -- db/migration
```

**Tanpa migrasi baru**, cukup jalankan image lama:

```sh
sed -i "s/^CATAT_VERSION=.*/CATAT_VERSION=<versi-lama>/" .env
docker compose up -d --no-build --wait api
```

**Ada migrasi baru:** image lama tidak mengenal versi skema yang lebih tinggi
dan akan terus restart (`no migration found for version N`). Turunkan skema
**dengan image baru** dulu (`.env` masih berisi versi baru). Migrasi turun bisa
menghapus data di tabel atau kolom baru, jadi backup lebih dulu.

```sh
sh deploy/backup.sh
docker compose stop api
# 1 = jumlah migrasi yang ditambahkan rilis itu
docker compose run --rm --no-deps --entrypoint sh api -c \
  '/app/migrate -path /app/db/migration -database "$DB_SOURCE" down 1'
sed -i "s/^CATAT_VERSION=.*/CATAT_VERSION=<versi-lama>/" .env
docker compose up -d --no-build --wait api
```

Alternatifnya, restore backup yang dibuat tepat sebelum update (transaksi
sesudahnya hilang).

`--no-build` memakai image yang masih ada di server. Bila sudah terhapus:
`git checkout <versi-lama> && docker compose up -d --build --wait api`, lalu kembali ke
`git checkout main` setelah diperbaiki.

## Memindahkan data lama

Untuk database PostgreSQL yang dipakai deployment EKS. Alamatnya ada di
`DB_SOURCE`, di AWS Secrets Manager dengan nama `catat`. Versi mayor server lama
harus 17 atau lebih rendah; bila lebih baru, naikkan versi image `postgres` di
compose produksi sebelum memakainya.

1. Selesaikan langkah 1 sampai 6 di atas. DNS dan pengguna masih ke sistem lama.
2. **Hentikan penulisan ke sistem lama** (matikan API lama), agar tidak ada
   transaksi yang tertinggal.
3. Ambil dump dari mesin yang bisa menjangkau database lama. Bila database
   hanya bisa diakses dari dalam jaringan AWS, jalankan dari sana lalu salin
   filenya ke VPS.

   ```sh
   read -rs OLD_DB_URL && export OLD_DB_URL     # tempel URL; tidak masuk history
   (umask 077; docker run --rm -e OLD_DB_URL postgres:17-alpine \
     sh -c 'pg_dump -Fc --no-owner --no-acl "$OLD_DB_URL"' > /var/backups/catat/lama.dump)
   unset OLD_DB_URL
   ```

4. Restore dengan langkah di bagian [Restore](#restore), `FILE=/var/backups/catat/lama.dump`, tetapi
   **jangan jalankan** `docker compose start api` dulu.
5. Cek versi skema:

   ```sh
   docker compose exec -T postgres psql -U catat -d catat -c 'select version, dirty from schema_migrations'
   ```

   - Ada hasilnya dan `dirty` = `f`: lanjut. Migrasi yang belum ada diterapkan
     otomatis saat API start.
   - Tabel `schema_migrations` tidak ada (skema lama dibuat tanpa
     golang-migrate): pastikan skemanya memang sama dengan
     `db/migration/000001_init_mg.up.sql`, lalu tandai sebagai versi 1:

     ```sh
     docker compose run --rm --no-deps --entrypoint sh api -c \
       '/app/migrate -path /app/db/migration -database "$DB_SOURCE" force 1'
     ```

     Bila API terlanjur di-start dan log menyebut `Dirty database version 1`,
     perintah yang sama memperbaikinya.
6. `docker compose start api`, bandingkan jumlah baris `users`, `categories`,
   dan `transactions` dengan database lama.
7. Pindahkan DNS, selesaikan langkah 7 sampai 9, lalu hapus
   `/var/backups/catat/lama.dump`.

Karena `TOKEN_SYMMETRIC_KEY` baru, user lama perlu login ulang; datanya tetap.

## Setelah pindah

- `.github/workflows/deploy.yml` hanya bisa dipicu manual (`workflow_dispatch`).
  Perubahan itu berlaku begitu sudah ada di `main`.
- Resource AWS (EKS, ALB, ECR, database) tidak dimatikan oleh apa pun di repo
  ini dan tetap berbiaya sampai kamu hapus sendiri. Hapus setelah yakin data di
  VPS lengkap dan punya backup.

## Masalah umum

| Gejala | Periksa |
| --- | --- |
| `502` dari `/api/` | `docker compose ps` dan `docker compose logs api`; samakan `API_PORT` dengan Nginx. |
| API terus restart | Log: migrasi gagal, atau password database tidak cocok. |
| `redirect_uri_mismatch` dari Google | Redirect URI di console harus sama persis dengan `APP_URL` + `/api/users/google/callback`. |
| "Sesi login tidak valid" | Buka situs lewat domain di `APP_URL`, bukan IP atau `www`. |
| Semua pengunjung kena `429` bersamaan | Log API menunjukkan IP `172.30.57.1`: `TRUSTED_PROXIES` dan gateway tidak cocok. |
| `429` untuk satu pengunjung | Rate limit bekerja. Log Nginx menyebut `limiting requests` bila Nginx yang menolak. |
| `413` saat menyimpan | Body melebihi `client_max_body_size 8k`. |
| Build berhenti di `sha256sum` | Unduhan `migrate` rusak atau tidak sesuai checksum di `Dockerfile`. Jangan dilewati; cek koneksi lalu ulangi. |
| Subnet bentrok saat `up` | Ganti `CATAT_SUBNET` dan `CATAT_GATEWAY`. |
