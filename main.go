package main

import (
	"log/slog"
	"net/http"
	"os"

	"github.com/LiddleChild/event-soucing/internal/middleware"
)

func main() {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, nil)))

	if err := run(); err != nil {
		slog.Error("error occured", "error", err.Error())
		os.Exit(1)
	}
}

func run() error {
	mux := http.NewServeMux()

	srv := http.Server{
		Addr:    ":8080",
		Handler: middleware.Logger(mux),
	}

	return srv.ListenAndServe()
}
