package postgres

import (
	"fmt"

	"github.com/igorpereiravaz/golang-test/config"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

type Database struct {
	DB *gorm.DB
}

func InitConnection() (*Database, error) {
	host := config.GetString("POSTGRES_HOST")
	user := config.GetString("POSTGRES_USER")
	password := config.GetString("POSTGRES_PASSWORD")
	dbname := config.GetString("POSTGRES_DB")
	port := config.GetString("POSTGRES_PORT")

	dsn := fmt.Sprintf(
		"host=%s user=%s password=%s dbname=%s port=%s sslmode=disable TimeZone=UTC",
		host, user, password, dbname, port,
	)

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		return nil, err
	}

	return &Database{DB: db}, nil
}
