package api

import (
	"net/http"
	"todo/pkg/db"
)

func tasksHandler(w http.ResponseWriter, r *http.Request) {
	search := r.FormValue("search")
	tasks, err := db.GetTasks(search, 10)
	if err != nil {
		WriteJson(w, http.StatusInternalServerError, map[string]string{"error": "Internal server error"})
		return
	}
	WriteJson(w, http.StatusOK, map[string][]db.Task{"tasks": tasks})

}
