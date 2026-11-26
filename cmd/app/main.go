package main

import (
	"log"
	"os"
	"todo/pkg/db"
	"todo/server"
)

func main() {
	dbFile := "./scheduler.db"
	if envFile := os.Getenv("SCHEDULER_DBFILE"); envFile != "" {
		dbFile = envFile
	}

	if err := db.Init(dbFile); err != nil {
		log.Fatal(err)
	}
	defer db.Close()
	log.Println("Успешное подключение к SQLite")

	server.RunServer()
}
