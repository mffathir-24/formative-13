package bioskop

import (
	"errors"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
)

type Service interface {
	CreateBioskopService(ctx *gin.Context) (Bioskop, error)
	GetAllBioskopService(ctx *gin.Context) (result []Bioskop, err error)
	GetBioskopService(ctx *gin.Context) (Bioskop, error)
	UpdateBioskopService(ctx *gin.Context) (Bioskop, error)
	DeleteBioskopService(ctx *gin.Context) (err error)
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

func (s *userService) GetBioskopService(ctx *gin.Context) (result Bioskop, err error) {
	idStr := ctx.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		return Bioskop{}, errors.New("ID bioskop tidak valid")
	}

	if id <= 0 {
		return Bioskop{}, errors.New("ID bioskop harus lebih dari 0")
	}

	result, err = s.repository.GetBioskopRepository(id)
	if err != nil {
		return Bioskop{}, errors.New("bioskop tidak ditemukan")
	}

	return result, nil
}

func (s *userService) UpdateBioskopService(ctx *gin.Context) (result Bioskop, err error) {

	idStr := ctx.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		return Bioskop{}, errors.New("ID bioskop tidak valid")
	}

	if id <= 0 {
		return Bioskop{}, errors.New("ID bioskop harus lebih dari 0")
	}

	var bioskop Bioskop
	if err := ctx.ShouldBindJSON(&bioskop); err != nil {
		return Bioskop{}, errors.New("data request tidak valid")
	}

	bioskop.ID = id

	if strings.TrimSpace(bioskop.Nama) == "" {
		return Bioskop{}, errors.New("nama bioskop harus diisi")
	}

	if strings.TrimSpace(bioskop.Lokasi) == "" {
		return Bioskop{}, errors.New("lokasi bioskop harus diisi")
	}

	result, err = s.repository.UpdateBioskopRepository(bioskop)
	if err != nil {
		return Bioskop{}, err
	}

	return result, nil
}

func (s *userService) DeleteBioskopService(ctx *gin.Context) (err error) {
	idStr := ctx.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		return errors.New("ID bioskop tidak valid")
	}

	if id <= 0 {
		return errors.New("ID bioskop harus lebih dari 0")
	}

	err = s.repository.DeleteBioskopRepository(id)
	if err != nil {
		return err
	}

	return
}
