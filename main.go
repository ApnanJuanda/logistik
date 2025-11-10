package main

import (
	_ "github.com/joho/godotenv/autoload"
	"lion_logistik/config"
	"lion_logistik/db"
	"log"
)

func main() {
	// 1. halaman web crud user
	// 2. login page
	// 3. jwt token

	gormDB, sqlDB, err := db.Open()
	if err != nil {
		log.Fatal(err)
	}
	defer func() {
		if err = sqlDB.Close(); err != nil {
			log.Fatal(err)
		}
	}()

	if err = config.Router(gormDB); err != nil {
		log.Fatal(err)
	}
}
