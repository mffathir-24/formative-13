package bioskop

import (
	"errors"

	"github.com/gin-gonic/gin"
)

type Service interface {
	CreateBioskopService(ctx *gin.Context) (Bioskop, error)
	GetAllBioskopService(ctx *gin.Context) (result []Bioskop, err error)
}

type userService struct {
	repository Repository
}

func NewService(repository Repository) Service {
	return &userService{
		repository,
	}
}

func (s *userService) CreateBioskopService(ctx *gin.Context) (Bioskop, error) {
	var bioskop Bioskop

	if err := ctx.ShouldBindJSON(&bioskop); err != nil {
		return Bioskop{}, err
	}

	if bioskop.Nama == "" {
		return Bioskop{}, errors.New("nama bioskop harus diisi")
	}

	if bioskop.Lokasi == "" {
		return Bioskop{}, errors.New("lokasi bioskop harus diisi")
	}

	result, err := s.repository.CreateBioskopRepository(bioskop)
	if err != nil {
		return Bioskop{}, errors.New("gagal menambahkan bioskop: " + err.Error())
	}

	return result[0], nil
}

func (s *userService) GetAllBioskopService(ctx *gin.Context) ([]Bioskop, error) {
	bioskops, err := s.repository.GetAllBioskopRepository()
	if err != nil {
		return nil, errors.New("gagal mengambil data bioskop: " + err.Error())
	}

	return bioskops, nil
}
