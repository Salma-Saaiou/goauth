package database

import (
	"fmt"
	"log"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var DB *gorm.DB // DB is pointer * to a gorm.DB structure

func Connect(dsn string) { // function takes only one parameter called dsn stands for Data Source Name
	var err error    // stores any error returned by the db connection
	DB, err = gorm.Open(postgres.Open(dsn), &gorm.Config{})          // assigning the db and err var
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}
	fmt.Println("Database connected!")
}
