package db

import (
	"database/sql"
	"errors"
	"fmt"

	_ "modernc.org/sqlite"
)

var db *sql.DB

func Init(path string) error {

	var err error
	db, err = sql.Open("sqlite", path)
	if err != nil {
		return err
	}
	if err := db.Ping(); err != nil {
		db.Close()
		return err
	}
	return createTables(db)
}

func Close() error {
	if db != nil {
		return db.Close()
	}
	return nil
}

func createTables(conn *sql.DB) error {
	query := `
	CREATE TABLE IF NOT EXISTS scheduler (
		id      INTEGER PRIMARY KEY AUTOINCREMENT,
		date    CHAR(8) NOT NULL,
		title   VARCHAR(255) NOT NULL,
		comment TEXT,
		repeat  VARCHAR(128)
	)`
	if _, err := conn.Exec(query); err != nil {
		return fmt.Errorf("create table: %w", err)
	}
	return nil
}

type Task struct {
	ID      int64  `json:"id,string"`
	Date    string `json:"date"`
	Title   string `json:"title"`
	Comment string `json:"comment"`
	Repeat  string `json:"repeat"`
}

func AddTask(task *Task) (int64, error) {
	var id int64
	query := `INSERT INTO scheduler 
		(date, title, comment, repeat) 
		VALUES (?,?,?,?)`
	res, err := db.Exec(query, task.Date, task.Title, task.Comment, task.Repeat)
	if err == nil {
		id, err = res.LastInsertId()
	}
	return id, err
}
func GetTask(id int) (*Task, error) {
	var task Task
	query :=
		`SELECT id, date, title, comment, repeat
		FROM scheduler
		WHERE id = ?`
	row := db.QueryRow(query, id)

	err := row.Scan(
		&task.ID,
		&task.Date,
		&task.Title,
		&task.Comment,
		&task.Repeat,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}

		return nil, fmt.Errorf("row scan error: %w", err)
	}

	return &task, nil
}
func PutTask(task *Task) (err error) {
	query := `UPDATE scheduler
		SET date = ?, title = ?, comment = ?, repeat = ?
		WHERE id = ?`
	res, err := db.Exec(query, task.Date, task.Title, task.Comment, task.Repeat, task.ID)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return fmt.Errorf("task with id %d not found", task.ID)
	}
	return nil
}
func DeleteTask(id int) error {
	query := `DELETE FROM scheduler WHERE id =?`
	res, err := db.Exec(query, id)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return fmt.Errorf("task with id %d not found", id)
	}
	return nil
}
func UpdateTaskDate(task *Task) error {
	query := `UPDATE scheduler
		SET date = ?
		WHERE id = ?`
	_, err := db.Exec(query, task.Date, task.ID)
	if err != nil {
		return err
	}

	return nil
}
