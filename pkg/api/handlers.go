package api

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"time"
	"todo/pkg/db"
)

func taskHandler(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodPost:
		AddTaskHandler(w, r)
	case http.MethodGet:
		GetTaskHandler(w, r)
	//case http.MethodPut:
	//PutTaskHandler(w, r)
	//case http.MethodDelete:
	//DeleteTaskHandler(w, r)
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func tasksHandler(w http.ResponseWriter, r *http.Request) {
	search := r.FormValue("search")
	tasks, err := db.GetTasks(search, 10)
	if err != nil {
		writeJson(w, http.StatusInternalServerError, map[string]string{"error": "Internal server error"})
	}
	writeJson(w, http.StatusOK, map[string][]db.Task{"tasks": tasks})

}

func nextDateHandler(w http.ResponseWriter, r *http.Request) {
	nowStr := r.FormValue("now")
	dateStr := r.FormValue("date")
	repeat := r.FormValue("repeat")

	now := time.Now()
	if nowStr != "" {
		var err error
		now, err = time.Parse(dateFormat, nowStr)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
	}

	next, err := NextDate(now, dateStr, repeat)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	w.Write([]byte(next))
}

// хелпер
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

// хелпер
func writeJson(w http.ResponseWriter, status int, data any) error {
	w.Header().Set("Content-Type", "application/json; charset=UTF-8")
	w.WriteHeader(status)
	return json.NewEncoder(w).Encode(data)
}

// Ад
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

// Гет
func GetTaskHandler(w http.ResponseWriter, r *http.Request) {
	idStr := r.FormValue("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		writeJson(w, http.StatusBadRequest, map[string]string{"error": "wrong id" + err.Error()})
		return
	}
	if err != nil || id <= 0 {
		writeJson(w, http.StatusBadRequest, map[string]string{
			"error": "invalid task id",
		})
		return
	}
	task, err := db.GetTask(id)
	if err != nil {
		writeJson(w, http.StatusBadRequest, map[string]string{"error": "get task error" + err.Error()})
		return
	}
	if errors.Is(err, sql.ErrNoRows) {
		writeJson(w, http.StatusNotFound, map[string]string{
			"error": "задача не найдена",
		})
		return
	}
	writeJson(w, http.StatusOK, task)
}

// Пут
func PutTaskHandler(w http.ResponseWriter, r *http.Request) {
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
	err = db.PutTask(&task)
	if err != nil {

		writeJson(w, http.StatusBadRequest, map[string]string{"error": "update task failed" + err.Error()})

		return
	}
	writeJson(w, http.StatusOK, map[int64]string{task.ID: "задача обновлена"})
}
