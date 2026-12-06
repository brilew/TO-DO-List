package api

import "net/http"

func Init(mux *http.ServeMux) {
	mux.HandleFunc("/api/signin", signinHandler)
	mux.HandleFunc("/api/nextdate", auth(http.HandlerFunc(nextDateHandler)))
	mux.HandleFunc("/api/task", auth(http.HandlerFunc(taskHandler)))
	mux.HandleFunc("/api/tasks", auth(http.HandlerFunc(tasksHandler)))
	mux.HandleFunc("/api/task/done", auth(http.HandlerFunc(doneTaskHandler)))
}
