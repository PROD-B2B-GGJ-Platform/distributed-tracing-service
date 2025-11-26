package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/PROD-B2B-GGJ-Platform/distributed-tracing-service/internal/config"
	"github.com/PROD-B2B-GGJ-Platform/distributed-tracing-service/internal/handler"
	"github.com/PROD-B2B-GGJ-Platform/distributed-tracing-service/internal/service"
	"github.com/gorilla/mux"
	"github.com/rs/cors"
)

func main() {
	cfg := config.Load()
	tracingService := service.NewTracingService(cfg)
	tracingHandler := handler.NewTracingHandler(tracingService)

	router := mux.NewRouter()

	router.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"status":"healthy"}`))
	}).Methods("GET")

	api := router.PathPrefix("/api/v1").Subrouter()
	api.HandleFunc("/traces/{traceId}", tracingHandler.GetTrace).Methods("GET")
	api.HandleFunc("/traces/search", tracingHandler.SearchTraces).Methods("GET")
	api.HandleFunc("/services", tracingHandler.GetServices).Methods("GET")
	api.HandleFunc("/services/dependencies", tracingHandler.GetDependencies).Methods("GET")

	c := cors.New(cors.Options{
		AllowedOrigins: []string{"*"},
		AllowedMethods: []string{"GET", "POST", "OPTIONS"},
		AllowedHeaders: []string{"*"},
	})

	srv := &http.Server{
		Addr:         cfg.ServerAddress,
		Handler:      c.Handler(router),
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
	}

	go func() {
		log.Printf("Starting distributed tracing service on %s", cfg.ServerAddress)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server failed: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	srv.Shutdown(ctx)
}

