# Product Service

Service ini adalah bagian dari microservices `MICRO-SAYUR` yang menangani domain produk dan kategori.

## Tujuan README

Dokumentasi ini dibuat untuk memudahkan setup ulang saat project di-clone kembali di kemudian hari.

---

## 1) Prasyarat

Pastikan environment lokal sudah memiliki:

- Go (disarankan versi yang kompatibel dengan `go.mod`)
- PostgreSQL
- Git
- (Opsional) tool migration SQL, misalnya `golang-migrate` CLI

---

## 2) Struktur Folder Singkat

```txt
product-service/
├─ cmd/
├─ config/
│  ├─ config.go
│  ├─ database.go
│  ├─ rabbitmq.go
│  └─ redis.go
├─ database/
│  └─ migrations/
├─ internal/
├─ utils/
├─ .env
├─ go.mod
└─ go.sum
```

---

## 3) Konfigurasi Environment Variable

Service membaca konfigurasi dari environment variables (melalui Viper).  
Berikut key yang digunakan berdasarkan `config/config.go`:

### App

- `APP_PORT`
- `APP_ENV`
- `JWT_SECRET_KEY`

### Database (PostgreSQL)

- `DATABASE_HOST`
- `DATABASE_PORT`
- `DATABASE_USER`
- `DATABASE_PASSWORD`
- `DATABASE_NAME`
- `DATABASE_MAX_OPEN_CONNECTIONS`
- `DATABASE_MAX_IDLE_CONNECTIONS`

### RabbitMQ

- `RABBITMQ_HOST`
- `RABBITMQ_PORT`
- `RABBITMQ_USER`
- `RABBITMQ_PASSWORD`

### Storage (Supabase)

- `SUPABASE_STORAGE_URL`
- `SUPABASE_STORAGE_KEY`
- `SUPABASE_STORAGE_BUCKET`

### Redis

- `REDIS_HOST`
- `REDIS_PORT`

> Catatan: isi nilai variable sesuai environment lokal/dev Anda.

---

## 4) Setup Awal Setelah Clone

Dari root repository:

```bash
cd product-service
go mod tidy
```

---

## 5) Menjalankan Service

Saat ini folder `cmd/` belum berisi entrypoint yang terdeteksi, jadi jalankan service mengikuti command utama yang Anda gunakan di project ini (misalnya nantinya `go run main.go` atau command pada file `cmd/...` saat sudah tersedia).

Jika entrypoint sudah ditambahkan, contoh umum:

```bash
go run .
```

atau

```bash
go run ./cmd/<nama-command>
```

---

## 6) Menjalankan Migration

Folder migration berada di:

```txt
database/migrations
```

File yang ada saat ini:

- `000002_create_categories_table.up.sql`
- `000002_create_categories_table.down.sql`
- `000003_create_products_table.up.sql`
- `000003_create_products_table.down.sql`

Jika menggunakan `golang-migrate` CLI, contoh:

```bash
migrate -path database/migrations -database "postgres://USER:PASSWORD@HOST:PORT/DBNAME?sslmode=disable" up
```

Rollback 1 langkah:

```bash
migrate -path database/migrations -database "postgres://USER:PASSWORD@HOST:PORT/DBNAME?sslmode=disable" down 1
```

---

## 7) Catatan Penting Terkait Error Migration

Jika muncul error seperti:

```txt
pq: syntax error at or near "icon"
```

Penyebab paling umum:

- ada definisi kolom SQL yang tidak dipisah koma `,`
- atau ada teks non-SQL yang tidak ditulis sebagai komentar SQL

Contoh yang benar di migration:

- setiap kolom dipisahkan koma
- catatan penjelasan ditulis dengan komentar SQL `-- ...`

---

## 8) Verifikasi Cepat Pasca Migration

Setelah migration sukses, cek:

1. Tabel `categories` terbentuk.
2. Kolom penting tersedia:
   - `id, parent_id, name, icon, status, slug, description, created_at, updated_at, deleted_at`
3. Index terbentuk:
   - `idx_categories_status`
   - `idx_categories_slug`

---

## 9) Troubleshooting Singkat

- **Gagal konek DB**  
  Cek `DATABASE_HOST`, `DATABASE_PORT`, `DATABASE_USER`, `DATABASE_PASSWORD`, `DATABASE_NAME`.
- **Pool koneksi tidak sesuai**  
  Sesuaikan `DATABASE_MAX_OPEN_CONNECTIONS` dan `DATABASE_MAX_IDLE_CONNECTIONS`.
- **Migration gagal parse SQL**  
  Pastikan file `.sql` hanya berisi sintaks SQL valid + komentar SQL (`--` / `/* ... */`).

---

README ini bisa dijadikan acuan awal setiap kali clone ulang project agar setup lebih cepat dan konsisten.
