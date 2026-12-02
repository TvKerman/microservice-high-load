package main

import (
	"log"
	"net/http"
	_ "os"
	"time"

	"github.com/gorilla/mux"

	"go-microservice/handlers"
	"go-microservice/metrics"
	"go-microservice/services"
	"go-microservice/utils"
)

func main() {
	utils.InitAuditLogger()

	if err := utils.InitRateLimiter(); err != nil {
		log.Fatalf("rate limiter init failed: %v", err)
	}

	userSvc := services.NewUserService()

	integrationSvc, err := services.NewIntegrationService()
	if err != nil {
		log.Fatalf("integration service init failed: %v", err)
	}

	userHandler := handlers.NewUserHandler(userSvc, integrationSvc)

	r := mux.NewRouter()

	api := r.PathPrefix("/api").Subrouter()
	api.Use(utils.RateLimitMiddleware)
	api.HandleFunc("/users", userHandler.List).Methods(http.MethodGet)
	api.HandleFunc("/users", userHandler.Create).Methods(http.MethodPost)
	api.HandleFunc("/users/{id:[0-9]+}", userHandler.Get).Methods(http.MethodGet)
	api.HandleFunc("/users/{id:[0-9]+}", userHandler.Update).Methods(http.MethodPut)
	api.HandleFunc("/users/{id:[0-9]+}", userHandler.Delete).Methods(http.MethodDelete)

	r.Handle("/metrics", metrics.Handler())

	var handler http.Handler = r
	handler = metrics.MetricsMiddleware(handler)

	srv := &http.Server{
		Addr:         ":8080",
		Handler:      handler,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  30 * time.Second,
	}

	log.Printf("server listening on %s", srv.Addr)
	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("server error: %v", err)
	}
}
