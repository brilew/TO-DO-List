package main

import (
	"database/sql"
	"log"

	_ "modernc.org/sqlite"
)

func createTables(db *sql.DB) {

	query := `
	CREATE TABLE IF NOT EXISTS scheduler (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
	 	date CHAR(8) NOT NULL DEFAULT "",
		title varchar NOT NULL,
		comment TEXT NOT NULL,
		repeat VARCHAR(128)
		
	)`

	if _, err := db.Exec(query); err != nil {
		log.Fatal(err)
	}
	query = `
	CREATE INDEX IF NOT EXISTS index_date ON scheduler(date);
	`
	if _, err := db.Exec(query); err != nil {
		log.Fatal(err)
	}

}
func main() {
	db, err := sql.Open("sqlite", "./scheduler.db")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	createTables(db)
	log.Println("Таблицы созданы успешно")
}
