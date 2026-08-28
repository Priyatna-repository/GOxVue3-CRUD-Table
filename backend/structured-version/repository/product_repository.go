package repository

import (
	"database/sql"

	"golearn/structured-version/models"
)

type ProductRepository interface {
	GetAll() ([]models.Product, error)
	GetByID(id int) (models.Product, error)
	Create(p models.Product) (models.Product, error)
	Update(id int, p models.Product) (models.Product, error)
	Delete(id int) error
}

// INTERFACE = kontrak. Isinya cuma daftar method yang HARUS ada, tanpa implementasi.
// Manfaatnya: handler nanti cuma perlu tau "ada sesuatu yang bisa GetAll/Create/dst",
// gak peduli itu Postgres, MySQL, atau bahkan data palsu buat testing.
// Ini pola favorit ditanya interview: "pernah pakai interface buat apa di Go?" -> ini jawabannya.

type postgresProductRepository struct {
	db *sql.DB
}

// huruf kecil di depan (postgresProductRepository) = UNEXPORTED, sengaja disembunyikan
// dari luar package ini. Orang luar cuma boleh akses lewat interface ProductRepository
// dan constructor di bawah -- gak boleh bikin struct ini langsung dari package lain.

func NewPostgresProductRepository(db *sql.DB) ProductRepository {
	return &postgresProductRepository{db: db}
}

// "constructor function" -- Go gak punya constructor bawaan kayak class di bahasa lain,
// ini pola konvensinya: fungsi NewXxx() yang balikin instance siap pakai.
// PERHATIKAN return type-nya "ProductRepository" (interface), BUKAN "*postgresProductRepository".
// Ini yang bikin caller (main.go nanti) cuma kenal interface-nya, implementasinya disembunyikan.

func (r *postgresProductRepository) GetAll() ([]models.Product, error) {
	rows, err := r.db.Query("SELECT id, name, price FROM products ORDER BY id")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var products []models.Product
	for rows.Next() {
		var p models.Product
		if err := rows.Scan(&p.ID, &p.Name, &p.Price); err != nil {
			return nil, err
		}
		products = append(products, p)
	}
	return products, nil
}

func (r *postgresProductRepository) GetByID(id int) (models.Product, error) {
	var p models.Product
	err := r.db.QueryRow("SELECT id, name, price FROM products WHERE id = $1", id).Scan(&p.ID, &p.Name, &p.Price)
	return p, err
}

func (r *postgresProductRepository) Create(p models.Product) (models.Product, error) {
	err := r.db.QueryRow(
		"INSERT INTO products (name, price) VALUES ($1, $2) RETURNING id",
		p.Name, p.Price,
	).Scan(&p.ID)
	return p, err
}

func (r *postgresProductRepository) Update(id int, p models.Product) (models.Product, error) {
	result, err := r.db.Exec("UPDATE products SET name = $1, price = $2 WHERE id = $3", p.Name, p.Price, id)
	if err != nil {
		return models.Product{}, err
	}
	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		return models.Product{}, sql.ErrNoRows
	}
	p.ID = id
	return p, nil
}

func (r *postgresProductRepository) Delete(id int) error {
	result, err := r.db.Exec("DELETE FROM products WHERE id = $1", id)
	if err != nil {
		return err
	}
	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		return sql.ErrNoRows
	}
	return nil
}

// SEMUA raw SQL query cuma ada di file ini, di seluruh project. Handler dan main.go
// TIDAK PERNAH nulis SQL sama sekali -- itu inti dari separation of concerns ini.
