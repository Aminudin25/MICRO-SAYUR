CREATE TABLE IF NOT EXISTS categories(
   id SERIAL PRIMARY KEY,
   parent_id BIGINT NULL,
   name VARCHAR(100) NOT NULL,
   icon VARCHAR(255) NOT NULL,
   status BOOLEAN NOT NULL DEFAULT TRUE,
   slug VARCHAR(100) UNIQUE NULL,
   description TEXT NULL,
   created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
   updated_at TIMESTAMP NULL,
   deleted_at TIMESTAMP NULL
);

-- NOTE:
-- Index di bawah ini ditambahkan untuk mempercepat query berdasarkan `status` dan `slug`,
-- karena kedua kolom tersebut sering dipakai untuk filter dan pencarian kategori.
-- Dengan index, database tidak perlu full table scan untuk kondisi yang relevan.
-- Contoh query yang diuntungkan:
-- SELECT * FROM categories WHERE status = true AND slug = 'electronics';

CREATE INDEX idx_categories_status ON categories(status);
CREATE INDEX idx_categories_slug ON categories(slug);