package bioskop

type Bioskop struct {
	ID     int
	Nama   string
	Lokasi string
	Rating float64
}

var (
	DummyBioskop []Bioskop
)
