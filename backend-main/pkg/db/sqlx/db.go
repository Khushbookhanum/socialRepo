package sqlx

import (
	"fmt"
	"log"

	"github.com/jmoiron/sqlx"
	_ "github.com/lib/pq"
)

type DbConfig struct {
	Driver    string
	User      string
	Password  string
	DBName    string
	DBsslMode string
}

const (
	POSTGRES = "postgres"
)

type Database struct {
	DB *sqlx.DB
}

func NewDBConn(dbConf *DbConfig) (*sqlx.DB, error) {
	connStr := fmt.Sprintf("user=%s password=%s dbname=%s sslmode=%s", dbConf.User, dbConf.Password, dbConf.DBName, dbConf.DBsslMode)

	db, err := sqlx.Connect(POSTGRES, connStr)
	if err != nil {
		log.Fatalln(err)
	}

	return db, nil
}
