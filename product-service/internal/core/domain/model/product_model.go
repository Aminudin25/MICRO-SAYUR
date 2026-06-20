package model

import "time"

// Product merepresentasikan entitas produk dari tabel products di database PostgreSQL.
// Struct ini digunakan sebagai model data untuk operasi CRUD produk dalam microservice.
type Product struct {
	// ID adalah identitas unik dari produk, berfungsi sebagai primary key di database
	ID int64 `gorm:"primaryKey"`

	// CategorySlug adalah slug/identifier unik dari kategori produk, digunakan untuk relasi dengan tabel kategori
	// Field ini di-index untuk meningkatkan performa query pencarian berdasarkan kategori
	CategorySlug string `gorm:"index"`

	// ParentID adalah ID produk parent (untuk produk variant).
	// Menggunakan pointer karena produk bisa tidak memiliki parent produk (nil)
	ParentID *int64

	// Name adalah nama/judul dari produk
	Name string

	// Image adalah URL atau path dari gambar produk yang ditampilkan
	Image string

	// Description adalah deskripsi detail mengenai produk, fitur, dan spesifikasinya
	Description string

	// RegulerPrice adalah harga normal/regular dari produk sebelum ada diskon
	RegulerPrice float64

	// SalePrice adalah harga jual/harga setelah diskon yang diterapkan.
	// Field ini di-index untuk mempercepat query sorting berdasarkan harga
	SalePrice float64 `gorm:"index"`

	// Unit adalah satuan ukuran produk (misalnya: kg, liter, pcs, dll)
	Unit string

	// Weight adalah berat produk dalam gram, digunakan untuk perhitungan ongkir
	Weight int

	// Stock adalah jumlah stok produk yang tersedia di gudang
	Stock int

	// Variant adalah jumlah variant/varian yang dimiliki produk ini
	Variant int

	// Status adalah status produk (aktif, nonaktif, draft, dll) untuk menentukan apakah produk bisa ditampilkan
	Status string `gorm:"index"`

	Category Category `gorm:"foreignKey:Slug; references:CategorySlug"`

	// CreatedAt adalah timestamp kapan produk pertama kali dibuat/ditambahkan ke database
	CreatedAt time.Time

	// UpdatedAt adalah timestamp kapan produk terakhir diperbarui
	UpdatedAt time.Time

	// DeletedAt adalah timestamp soft delete produk (untuk logical delete, tidak menghapus dari database)
	// Menggunakan pointer karena produk yang belum dihapus akan memiliki nilai nil
	DeletedAt *time.Time
}
