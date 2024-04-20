package mysql

import (
	"fmt"

	"github.com/HamzaAnis/spaceship-api/pkg/config"
	"github.com/jmoiron/sqlx"
)

func (m *mysqlImpl) GetDB() *sqlx.DB {
	return m.db
}

func connect() (*sqlx.DB, error) {
	mysqlInfo := fmt.Sprintf("%s:%s@tcp(%s:%v)/%s?charset=utf8&parseTime=True&loc=Local",
		config.Cfg.MySqlUser, config.Cfg.MySqlPassword, config.Cfg.MySqlHost, config.Cfg.MySqlPort, config.Cfg.MySqlDBName)

	db, err := sqlx.Open("mysql", mysqlInfo)
	if err != nil {
		return nil, fmt.Errorf("failed to open database connection: %v", err)
	}

	err = db.Ping()
	if err != nil {
		return nil, fmt.Errorf("failed to connect to database: %v", err)
	}

	log.Info("⛁ Connected to MySQL Database!")
	return db, nil
}
