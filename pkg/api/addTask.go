package api

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
	"todo/pkg/db"
)

func checkDate(task *db.Task) error {
	now := time.Now()

	if task.Date == "" {
		task.Date = now.Format(dateFormat)
	}

	t, err := time.Parse(dateFormat, task.Date)
	if err != nil {
		return fmt.Errorf("wrong date format: %w", err)
	}

	var next string
	if task.Repeat != "" {
		next, err = NextDate(now, task.Date, task.Repeat)
		if err != nil {
			return fmt.Errorf("wrong repeat: %w", err)
		}
	}

	if afterNow(now, t) {
		if task.Repeat == "" {
			task.Date = now.Format(dateFormat)
		} else {
			task.Date = next
		}
	}

	return nil
}

func writeJson(w http.ResponseWriter, status int, data any) error {
	w.Header().Set("Content-Type", "application/json; charset=UTF-8")
	w.WriteHeader(status)
	return json.NewEncoder(w).Encode(data)
}
func AddTaskHandler(w http.ResponseWriter, r *http.Request) {
	var task db.Task
	data, err := io.ReadAll(r.Body)
	if err != nil {
		writeJson(w, http.StatusBadRequest, map[string]string{"error": "failed to read body"})
		return
	}
	err = json.Unmarshal(data, &task)
	if err != nil {

		writeJson(w, http.StatusBadRequest, map[string]string{"error": "failed JSON" + err.Error()})

		return
	}
	if task.Title == "" {
		writeJson(w, http.StatusBadRequest, map[string]string{"error": "bad title"})
		return
	}
	if err := checkDate(&task); err != nil {
		writeJson(w, http.StatusBadRequest, map[string]string{"error": "bad date" + err.Error()})
		return
	}
	id, err := db.AddTask(&task)
	if err != nil {

		writeJson(w, http.StatusBadRequest, map[string]string{"error": "add task failed" + err.Error()})

		return
	}
	writeJson(w, http.StatusOK, map[string]int64{"id": id})
}
