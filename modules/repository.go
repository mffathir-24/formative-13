package bioskop

import "database/sql"

type Repository interface {
	CreateBioskopRepository(bioskop Bioskop) (result []Bioskop, err error)
	GetAllBioskopRepository() (result []Bioskop, err error)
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
