package api

import (
	"encoding/json"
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
	case http.MethodPut:
		PutTaskHandler(w, r)
	case http.MethodDelete:
		DeleteTaskHandler(w, r)
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

// Ад
func AddTaskHandler(w http.ResponseWriter, r *http.Request) {
	var task db.Task
	data, err := io.ReadAll(r.Body)
	if err != nil {
		WriteJson(w, http.StatusBadRequest, map[string]string{"error": "failed to read body"})
		return
	}
	err = json.Unmarshal(data, &task)
	if err != nil {

		WriteJson(w, http.StatusBadRequest, map[string]string{"error": "failed JSON" + err.Error()})

		return
	}
	if task.Title == "" {
		WriteJson(w, http.StatusBadRequest, map[string]string{"error": "bad title"})
		return
	}
	if err := checkDate(&task); err != nil {
		WriteJson(w, http.StatusBadRequest, map[string]string{"error": "bad date" + err.Error()})
		return
	}
	id, err := db.AddTask(&task)
	if err != nil {

		WriteJson(w, http.StatusBadRequest, map[string]string{"error": "add task failed" + err.Error()})

		return
	}
	WriteJson(w, http.StatusOK, map[string]int64{"id": id})
}

// Гет
func GetTaskHandler(w http.ResponseWriter, r *http.Request) {
	idStr := r.FormValue("id")
	id, err := strconv.Atoi(idStr)

	if err != nil || id <= 0 {
		WriteJson(w, http.StatusBadRequest, map[string]string{
			"error": "invalid task id",
		})
		return
	}
	task, err := db.GetTask(id)
	if err != nil {
		WriteJson(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	if task == nil {
		WriteJson(w, http.StatusNotFound, map[string]string{"error": "task not found"})
		return
	}
	WriteJson(w, http.StatusOK, task)
}

// Пут
func PutTaskHandler(w http.ResponseWriter, r *http.Request) {
	var task db.Task
	data, err := io.ReadAll(r.Body)
	if err != nil {
		WriteJson(w, http.StatusBadRequest, map[string]string{"error": "failed to read body"})
		return
	}
	err = json.Unmarshal(data, &task)
	if err != nil {

		WriteJson(w, http.StatusBadRequest, map[string]string{"error": "failed JSON" + err.Error()})

		return
	}
	if task.Title == "" {
		WriteJson(w, http.StatusBadRequest, map[string]string{"error": "bad title"})
		return
	}
	if err := checkDate(&task); err != nil {
		WriteJson(w, http.StatusBadRequest, map[string]string{"error": "bad date" + err.Error()})
		return
	}
	err = db.PutTask(&task)
	if err != nil {

		WriteJson(w, http.StatusBadRequest, map[string]string{"error": "update task failed" + err.Error()})

		return
	}
	WriteJson(w, http.StatusOK, map[int64]string{})
}

func doneTaskHandler(w http.ResponseWriter, r *http.Request) {
	idS := r.FormValue("id")
	id, err := strconv.Atoi(idS)
	if err != nil {

		WriteJson(w, http.StatusBadRequest, map[string]string{"error": "failed to get task" + err.Error()})

		return
	}

	task, err := db.GetTask(id)

	if err != nil {

		WriteJson(w, http.StatusBadRequest, map[string]string{"error": "failed to get task" + err.Error()})

		return
	}
	if task == nil {
		WriteJson(w, http.StatusNotFound, map[string]string{"error": "task not found"})
		return
	}

	if task.Repeat == "" {
		err = db.DeleteTask(id)
		if err != nil {
			WriteJson(w, http.StatusInternalServerError, map[string]string{"error": "failed to delete task" + err.Error()})
			return
		}
		WriteJson(w, http.StatusOK, map[string]string{})
		return
	}

	now := time.Now()
	nextDate, err := NextDate(now, task.Date, task.Repeat)
	if err != nil {
		WriteJson(w, http.StatusBadRequest, map[string]string{"error": "next date error" + err.Error()})
		return
	}

	task.Date = nextDate

	err = db.UpdateTaskDate(task)
	if err != nil {
		WriteJson(w, http.StatusInternalServerError, map[string]string{"error": "filed to update task" + err.Error()})
	}

	WriteJson(w, http.StatusOK, map[string]string{})

}

func DeleteTaskHandler(w http.ResponseWriter, r *http.Request) {
	idS := r.FormValue("id")
	id, err := strconv.Atoi(idS)
	if err != nil {
		WriteJson(w, http.StatusBadRequest, map[string]string{"error": "bad id" + err.Error()})
		return
	}
	err = db.DeleteTask(id)
	if err != nil {
		WriteJson(w, http.StatusInternalServerError, map[string]string{"error": "task not found" + err.Error()})
		return
	}
	WriteJson(w, http.StatusOK, map[string]string{})
}
