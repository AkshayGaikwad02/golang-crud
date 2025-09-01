package main

import (
	"context"
	"fmt"
	"log"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/akshaygaikwad/students-api/internal/config"
	"github.com/akshaygaikwad/students-api/internal/http/handlers/student"
	"github.com/akshaygaikwad/students-api/internal/storage/sqlserver"
)

func main() {
	//load config
	cfg := config.MustLoad()

	// setup sql server
	storage, err := sqlserver.New(cfg)
	if err != nil {
		log.Fatal("failed to connect to sql server: ", err)
	}

	slog.Info("Storage connected successfully", slog.String("env", cfg.Env), slog.String("storage_path", cfg.StoragePath), slog.String("version", "1.0.0"))
	fmt.Println("Storage connected successfully")
	//setup router
	router := http.NewServeMux()
	//health check endpoint
	// router.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
	// 	w.WriteHeader(http.StatusOK)
	// 	w.Write([]byte("OK"))
	// })

	router.HandleFunc("GET /api/students", student.GetList(storage))
	router.HandleFunc("POST /api/students", student.New(storage))
	router.HandleFunc("GET /api/students/{id}", student.GetById(storage))
	router.HandleFunc("PUT /api/students", student.UpdateStudent(storage))
	router.HandleFunc("DELETE /api/students/{id}", student.DeleteStudent(storage))

	//setup server
	server := &http.Server{
		Addr:    cfg.HttpServer.Addr,
		Handler: router,
	}

	slog.Info(("Environment: " + cfg.Env))
	slog.Info("starting server...", slog.String("address", cfg.HttpServer.Addr))

	done := make(chan os.Signal, 1)

	signal.Notify(done, os.Interrupt, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		err := server.ListenAndServe()
		if err != nil {
			log.Fatal("failed to start server: ", err)
		}
	}()

	<-done

	slog.Info("shutting down server...")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		slog.Error("failed to shutdown server: ", slog.String("error", err.Error()))
	}

	slog.Info("server shutdown successfully")
}
