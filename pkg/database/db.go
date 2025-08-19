package database

import (
	"database/sql"
	"fmt"
)

type ConfigDb struct {
	Host     string
	Port     int
	Username string
	Password string
	NameDB   string
}

func ConnectionDb(cfg ConfigDb) (*sql.DB, error) {
	connString := fmt.Sprintf("server = %s; id = %s, password = %s; port = %d; database = %s",
		cfg.Host, cfg.Username, cfg.Password, cfg.Port, cfg.NameDB)

	db, err := sql.Open("sqlserver", connString)
	if err != nil {
		return nil, err
	}

	defer db.Close()

	err = db.Ping()
	if err != nil {
		return nil, err
	}

	return db, nil
}
