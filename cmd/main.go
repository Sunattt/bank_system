package main

import (
	"bank_s/internal/handler"
	"bank_s/pkg/database"
	"fmt"
	"log"
)

func main() {
	log.Println("Start session!!!")

	db, err := database.ConnectionDb(database.ConfigDb{
		Host:     "localhost",
		Port:     1433,
		Username: "sa",
		Password: "123",
		NameDB:   "bankSystem",
	})
	if err != nil {
		log.Fatalf("error to initialize db: %s", err.Error())

	}

	handler.HomePage(db)

	fmt.Println("Успешное подключение к MS SQL Server!")

}
