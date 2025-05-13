package main

import (
	"context"
	"io/fs"
	"log/slog"
	"mime"
	"net/http"
	"os"
	"time"

	"github.com/gorilla/mux"
	"github.com/joho/godotenv"

	"github.com/andremedeiros/inferno/internal/api"
	"github.com/andremedeiros/inferno/internal/cmdutil"
	"github.com/andremedeiros/inferno/internal/service"
	"github.com/andremedeiros/inferno/ui"
)

func main() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	if err := godotenv.Load(); err != nil {
		slog.Error("failed to load .env file", slog.Any("error", err))

		return
	}

	reader, err := cmdutil.DatabasePool(ctx, os.Getenv("DATABASE_READER_URL"))
	if err != nil {
		slog.Error("failed to connect to database", slog.Any("error", err))

		return
	}

	_ = mime.AddExtensionType(".css", "text/css")

	dist, err := fs.Sub(ui.FS, "dist")
	if err != nil {
		slog.Error("failed to create file system", slog.Any("error", err))

		return
	}

	aggregatorSvc := service.NewAggregator(reader)

	api := api.NewAPI(aggregatorSvc)

	r := mux.NewRouter()
	r.HandleFunc("/api/locations", api.GetLocations).Methods("GET")
	r.PathPrefix("/").Handler(http.FileServer(http.FS(dist))).Methods("GET")

	srv := &http.Server{
		ReadTimeout: 5 * time.Second,
		Addr:        ":8080",
		Handler:     r,
	}

	go func() {
		if err := srv.ListenAndServe(); err != nil {
			slog.Error("failed to start server", slog.Any("error", err))

			panic(err)
		}
	}()

	slog.Info("server started", slog.Any("addr", srv.Addr))

	<-ctx.Done()

	if err := srv.Shutdown(ctx); err != nil {
		panic(err)
	}
}
