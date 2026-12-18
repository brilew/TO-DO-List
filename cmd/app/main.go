package main

import (
	"log"
	"os"
	"todo/pkg/db"
	"todo/server"
)

func main() {
	dbFile := "./scheduler.db"
	if envFile := os.Getenv("TODO_DBFILE"); envFile != "" {
		dbFile = envFile
	}

	if err := db.Init(dbFile); err != nil {
		log.Fatal(err)
	}

	log.Println("Успешное подключение к SQLite")

	if err := server.RunServer(); err != nil {
		db.Close()
		log.Fatal(err)
	}
	db.Close()
}
