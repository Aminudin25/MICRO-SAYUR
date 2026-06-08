package entity

// Business Logic Layer (BLL) untuk entitas kategori produk dalam microservice.
// Struct ini merepresentasikan data kategori yang digunakan dalam logika bisnis, berbeda dengan model yang merepresentasikan struktur tabel database.
// CategoryEntity digunakan untuk memisahkan logika bisnis dari detail implementasi database, sehingga memudahkan perubahan di masa depan tanpa mempengaruhi seluruh aplikasi.
type CategoryEntity struct {
	ID          int64
	ParentID    *int64
	Name        string
	Icon        string
	Slug        string
	Status      string
	Description string
	Products    []ProductEntity
}

type QueryStringEntity struct {
	Search    string
	Page      int
	Limit     int
	OrderBy   string
	OrderType string
}
