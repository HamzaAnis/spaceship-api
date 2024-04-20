package mysql

import (
	"github.com/HamzaAnis/spaceship-api/pkg/logger"
	_ "github.com/go-sql-driver/mysql"
	"github.com/jmoiron/sqlx"
)

var (
	log = logger.Logger("DB")
)

type MySQL interface {
	GetDB() *sqlx.DB
}

type mysqlImpl struct {
	db *sqlx.DB
}

// Assert that *mysqlImpl satisfies the MySQL interface
var _ MySQL = &mysqlImpl{}

func NewMySQL() *mysqlImpl {
	db, err := connect()
	if err != nil {
		log.Fatal(err)
	}

	return &mysqlImpl{
		db: db,
	}
}
