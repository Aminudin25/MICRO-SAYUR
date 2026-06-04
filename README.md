# MICRO-SAYUR

Monorepo microservices untuk aplikasi SAYUR.  
Repository ini berisi beberapa service yang dipisah per domain agar deployment, scaling, dan maintenance lebih mudah.

## Daftar Service

- `user-service`
- `product-service`
- `order-service`
- `payment-service`
- `notification-service`

---

## Struktur Repository (Ringkas)

```txt
MICRO-SAYUR/
├─ user-service/
├─ product-service/
├─ order-service/
├─ payment-service/
├─ notification-service/
└─ .gitignore
```

---

## Prasyarat Umum

Pastikan environment lokal sudah memiliki:

- Git
- Go (versi mengikuti masing-masing `go.mod` service)
- PostgreSQL
- Redis (jika service terkait membutuhkannya)
- RabbitMQ (jika service terkait membutuhkannya)
- (Opsional) tool migration SQL, misalnya `golang-migrate`

---

## Cara Clone & Setup Awal

```bash
git clone <url-repository>
cd MICRO-SAYUR
```

Lalu masuk ke service yang ingin dijalankan, contoh:

```bash
cd product-service
go mod tidy
```

> Ulangi langkah `go mod tidy` di service lain saat pertama kali setup.

---

## Konfigurasi Environment per Service

Setiap service menggunakan konfigurasi berbasis environment variables (umumnya melalui Viper).  
Siapkan file `.env` di masing-masing service sesuai kebutuhan key di folder `config/`.

Contoh area konfigurasi yang umum dipakai:

- App (`APP_PORT`, `APP_ENV`, dll)
- Database (`DATABASE_HOST`, `DATABASE_PORT`, `DATABASE_USER`, dll)
- Redis (`REDIS_HOST`, `REDIS_PORT`)
- RabbitMQ (`RABBITMQ_HOST`, `RABBITMQ_PORT`, dll)
- Storage (jika ada integrasi object storage)

---

## Menjalankan Service

Karena tiap service bisa punya entrypoint berbeda, jalankan dari folder service terkait sesuai command yang tersedia pada project tersebut.

Contoh umum:

```bash
go run .
```

atau

```bash
go run ./cmd/<nama-command>
```

---

## Menjalankan Migration

Umumnya migration berada di:

```txt
<service>/database/migrations
```

Contoh (jika memakai `golang-migrate` CLI):

```bash
migrate -path database/migrations -database "postgres://USER:PASSWORD@HOST:PORT/DBNAME?sslmode=disable" up
```

Rollback 1 step:

```bash
migrate -path database/migrations -database "postgres://USER:PASSWORD@HOST:PORT/DBNAME?sslmode=disable" down 1
```

---

## Catatan Khusus Product Service

Perbaikan migration kategori sudah dilakukan pada:

- `product-service/database/migrations/000002_create_categories_table.up.sql`

Poin penting:

1. Definisi kolom SQL sudah dipisahkan koma dengan benar.
2. Catatan penjelasan index ditulis sebagai komentar SQL valid (`-- ...`).
3. Index yang dibuat:
   - `idx_categories_status`
   - `idx_categories_slug`

Contoh query yang terbantu oleh index:

```sql
SELECT * FROM categories WHERE status = true AND slug = 'electronics';
```

---

## Alur Kerja yang Disarankan Saat Kembali Clone

1. Clone repository.
2. Masuk ke service yang ingin dikerjakan.
3. Jalankan `go mod tidy`.
4. Siapkan `.env` service tersebut.
5. Pastikan dependency eksternal (PostgreSQL/Redis/RabbitMQ) aktif.
6. Jalankan migration service (jika ada).
7. Jalankan service.

---

## Troubleshooting Umum

- **Error koneksi database**
  - Cek `DATABASE_HOST`, `DATABASE_PORT`, `DATABASE_USER`, `DATABASE_PASSWORD`, `DATABASE_NAME`.
- **Error migration SQL**
  - Pastikan file `.sql` hanya berisi sintaks SQL valid + komentar SQL (`--` atau `/* ... */`).
- **Service tidak jalan karena config kosong**
  - Pastikan `.env` di service terkait sudah dibuat dan key-nya sesuai file `config/*.go`.

---

Dokumen ini berfungsi sebagai panduan utama lintas service.  
Untuk detail implementasi per service, tambahkan/rujuk README lokal di masing-masing folder service.
