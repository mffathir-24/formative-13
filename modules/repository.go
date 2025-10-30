package bioskop

import (
	"database/sql"
	"errors"
)

type Repository interface {
	CreateBioskopRepository(bioskop Bioskop) (result []Bioskop, err error)
	GetAllBioskopRepository() (result []Bioskop, err error)
	GetBioskopRepository(id int) (Bioskop, error)
	DeleteBioskopRepository(id int) (err error)
	UpdateBioskopRepository(bioskop Bioskop) (Bioskop, error)
}

type repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) Repository {
	return &repository{db: db}
}

func (r *repository) CreateBioskopRepository(bioskop Bioskop) (result []Bioskop, err error) {
	query := `
        INSERT INTO bioskop (nama, lokasi, rating) 
        VALUES ($1, $2, $3) 
        RETURNING id
    `

	var id int
	err = r.db.QueryRow(query, bioskop.Nama, bioskop.Lokasi, bioskop.Rating).Scan(&id)
	if err != nil {
		return nil, err
	}

	bioskop.ID = id

	allBioskop, err := r.GetAllBioskopRepository()
	if err != nil {
		return nil, err
	}

	return allBioskop, nil
}

func (r *repository) GetAllBioskopRepository() ([]Bioskop, error) {
	query := "SELECT id, nama, lokasi, rating FROM bioskop ORDER BY id"
	rows, err := r.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var bioskops []Bioskop
	for rows.Next() {
		var bioskop Bioskop
		err := rows.Scan(&bioskop.ID, &bioskop.Nama, &bioskop.Lokasi, &bioskop.Rating)
		if err != nil {
			return nil, err
		}
		bioskops = append(bioskops, bioskop)
	}

	return bioskops, nil
}
func (r *repository) GetBioskopRepository(id int) (Bioskop, error) {
	sql := "SELECT id, nama, lokasi, rating FROM bioskop WHERE id = $1"

	var bioskop Bioskop
	err := r.db.QueryRow(sql, id).Scan(&bioskop.ID, &bioskop.Nama, &bioskop.Lokasi, &bioskop.Rating)

	if err != nil {
		return Bioskop{}, errors.New("gagal mengambil data bioskop: " + err.Error())
	}

	return bioskop, nil
}

func (r *repository) UpdateBioskopRepository(bioskop Bioskop) (Bioskop, error) {
	sql := "UPDATE bioskop SET nama = $1, lokasi = $2, rating = $3 WHERE id = $4 RETURNING id, nama, lokasi, rating"

	var updatedBioskop Bioskop
	err := r.db.QueryRow(sql, bioskop.Nama, bioskop.Lokasi, bioskop.Rating, bioskop.ID).
		Scan(&updatedBioskop.ID, &updatedBioskop.Nama, &updatedBioskop.Lokasi, &updatedBioskop.Rating)

	if err != nil {
		return Bioskop{}, errors.New("gagal mengupdate bioskop: " + err.Error())
	}

	return updatedBioskop, nil
}

func (r *repository) DeleteBioskopRepository(id int) (err error) {

	sql := "DELETE FROM bioskop WHERE id = $1"

	result, err := r.db.Exec(sql, id)
	if err != nil {
		return errors.New("gagal menghapus bioskop: " + err.Error())
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return errors.New("gagal memeriksa rows affected: " + err.Error())
	}

	if rowsAffected == 0 {
		return errors.New("bioskop tidak ditemukan")
	}

	return nil
}
