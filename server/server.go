package server

import (
	"log"
	"net/http"
	"os"
	"todo/pkg/api"
)

func RunServer() error {
	port := defaultPort
	if envPort := os.Getenv("TODO_PORT"); envPort != "" {
		port = envPort
	}

	mux := http.NewServeMux()
	mux.Handle("/", http.FileServer(http.Dir(webDir)))
	api.Init(mux)

	addr := "[::]:" + port
	log.Printf("listening on %s, serving %s", addr, webDir)
	if err := http.ListenAndServe(addr, mux); err != nil {
		return err
	}
	return nil
}
