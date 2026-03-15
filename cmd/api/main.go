package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"myproject_api/internal/handlers"
	"myproject_api/internal/service"
	"myproject_api/internal/storage/postgres"
)

func main() {
	ctx := context.Background()

	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		dsn = "postgres://todo:todo@localhost:5433/todo_db?sslmode=disable"
	}

	pgStorage, err := postgres.NewPostgresStorage(ctx, dsn)
	if err != nil {
		log.Fatal(err)
	}
	defer pgStorage.Close()

	logger := log.New(os.Stdout, "[api] ", log.LstdFlags|log.Lmicroseconds)

	svc := service.NewTaskService(pgStorage)
	handler := handlers.NewTaskHandler(svc)

	mux := http.NewServeMux()

	mux.HandleFunc("POST /api/tasks", handler.CreateTask)
	mux.HandleFunc("GET /api/tasks", handler.GetAllTasks)
	mux.HandleFunc("GET /api/tasks/", handler.GetTask)
	mux.HandleFunc("PUT /api/tasks/", handler.UpdateTask)
	mux.HandleFunc("DELETE /api/tasks/", handler.DeleteTask)

	loggedMux := loggingMiddleware(logger)(mux)

	server := &http.Server{
		Addr:         ":8080",
		Handler:      loggedMux,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  30 * time.Second,
	}

	go func() {
		logger.Printf("Starting server on %s", server.Addr)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Fatalf("Server failed: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logger.Println("Shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		logger.Fatalf("Server forced shutdown: %v", err)
	}

	logger.Println("Server stopped")
}

func loggingMiddleware(logger *log.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()
			rw := &responseWriter{ResponseWriter: w, statusCode: http.StatusOK}
			next.ServeHTTP(rw, r)
			duration := time.Since(start)

			logger.Printf("%s %s %d %s %v",
				r.Method,
				r.URL.Path,
				rw.statusCode,
				r.RemoteAddr,
				duration,
			)
		})
	}
}

type responseWriter struct {
	http.ResponseWriter
	statusCode int
}

func (rw *responseWriter) WriteHeader(code int) {
	rw.statusCode = code
	rw.ResponseWriter.WriteHeader(code)
}
