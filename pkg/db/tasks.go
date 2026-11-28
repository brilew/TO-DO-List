package db

import (
	"database/sql"
	"fmt"
)

func GetTasks(search string, limit int) ([]Task, error) {

	var (
		rows *sql.Rows
		err  error
	)
	if search == "" {
		rows, err = db.Query(`SELECT id, date, title, comment, repeat FROM scheduler ORDER BY date ASC LIMIT ?`, limit)
	} else {
		pattern := "%" + search + "%"
		rows, err = db.Query(`SELECT id, date, title, comment, repeat FROM scheduler
			WHERE title LIKE ? OR comment LIKE ? ORDER BY date ASC LIMIT ?`,
			pattern, pattern, limit)
	}
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	tasks := []Task{}
	for rows.Next() {
		var task Task
		err := rows.Scan(
			&task.ID,
			&task.Date,
			&task.Title,
			&task.Comment,
			&task.Repeat,
		)
		if err != nil {
			return nil, fmt.Errorf("row scan error: %w", err)
		}
		tasks = append(tasks, task)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rows error: %w", err)
	}

	return tasks, nil
}
