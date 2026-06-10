package conv

import "strings"

// generateSlug digunakan untuk mengubah nama kategori menjadi slug yang dapat digunakan dalam URL.
// Contohnya, jika nama kategori adalah "Elektronik", maka slug yang dihasilkan akan menjadi "elektronik".
// Fungsi ini mengubah semua huruf menjadi huruf kecil dan menggantikan spasi dengan tanda hubung (-).
func GenerateSlug(name string) string {
	slug := strings.ToLower(name)
	slug = strings.ReplaceAll(slug, " ", "-")

	return slug
}
