package handler

import (
	"database/sql"
	"fmt"
)

func HomePage(db *sql.DB) {
	str := fmt.Sprintf("Select * from Customer")
	rows, err := db.Query(str)
	if err != nil {
		panic(err)
	}

	fmt.Println(rows)
}
