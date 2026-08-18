package database

import (
	"database/sql"

	_ "github.com/go-sql-driver/mysql"
)

func ConnectDB() (*sql.DB, error) {

	// Connect to MySQL.
	// parseTime=true allows MySQL DATE/DATETIME
	// values to be converted into Go time.Time.
	dsn := "root:vamshi@123@tcp(127.0.0.1:3306)/people_db?parseTime=true"

	db, err := sql.Open("mysql", dsn)
	if err != nil {
		return nil, err
	}

	// Check whether the database connection is working.
	if err := db.Ping(); err != nil {
		return nil, err
	}

	return db, nil
}