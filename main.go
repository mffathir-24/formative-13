package main

import (
	"database/sql"
	"fmt"
	bioskop "gintugas/modules"
	"log"

	"github.com/gin-gonic/gin"
	_ "github.com/lib/pq"
)

const (
	host     = "localhost"
	port     = 5432
	user     = "postgres"
	password = "123"
	dbname   = "postgres"
)

var (
	db  *sql.DB
	err error
)

func main() {
	psqlinfo := fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s sslmode=disable",
		host, port, user, password, dbname)

	db, err = sql.Open("postgres", psqlinfo)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	err = db.Ping()
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("Berhasil Koneksi Ke Database")

	InitiateRouter(db)
}

func InitiateRouter(db *sql.DB) {
	router := gin.Default()

	bioskop.Initiator(router, db)

	router.Run(":8080")
}
