CREATE TABLE IF NOT EXISTS users (
    id SERIAL PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    email VARCHAR(255) UNIQUE NOT NULL,
    password VARCHAR(255) NOT NULL,
    phone VARCHAR(20) NULL,
    photo VARCHAR(255) NULL,
    address TEXT NULL,
    lattitude VARCHAR(50) NULL,
    longitude VARCHAR(50) NULL,
    is_verified BOOLEAN DEFAULT FALSE,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NULL,
    deleted_at TIMESTAMP NULL
);


-- digunakan untuk membuat index pada kolom email dan is_verified di tabel users.
CREATE INDEX idx_users_email ON users(email);
CREATE INDEX idx_users_is_verified ON users(is_verified);
-- Fungsinya:
-- Mempercepat pencarian/query pada kolom tersebut. Misal, saat melakukan pencarian user berdasarkan email (WHERE email = ...) atau filter berdasarkan status verifikasi (WHERE is_verified = true), query akan lebih cepat karena database tidak perlu memeriksa seluruh baris satu per satu.
-- Index sangat berguna untuk kolom yang sering digunakan pada kondisi pencarian (WHERE), pengurutan (ORDER BY), atau join.
-- Catatan:
-- Kolom email sudah memiliki constraint UNIQUE, sehingga secara implisit biasanya sudah ada index unik. Namun, menambah index eksplisit tidak masalah, meski bisa jadi redundant.