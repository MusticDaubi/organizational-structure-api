package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"organizational-structure-api/internal/config"
	"organizational-structure-api/internal/handler"
	"organizational-structure-api/internal/logger"
	"organizational-structure-api/internal/repository"
	"organizational-structure-api/internal/service"
)

// @title Organizational Structure API
// @version 1.0
// @description API для управления организационной структурой (подразделения и сотрудники)
// @host localhost:8080
// @BasePath /
// @schemes http
func main() {
	cfg := config.Load()
	log := logger.New(cfg.LogLevel, cfg.LogFormat)

	log.Info("Application starting",
		slog.String("port", cfg.AppPort),
		slog.String("log_level", cfg.LogLevel),
		slog.String("log_format", cfg.LogFormat),
	)

	dsn := repository.BuildDSN(
		cfg.DBHost,
		cfg.DBUser,
		cfg.DBPass,
		cfg.DBName,
		cfg.DBSSLMode,
		cfg.DBPort,
	)

	db, err := repository.NewDB(dsn, log)
	if err != nil {
		log.Error("Failed to connect to database", slog.String("error", err.Error()))
		os.Exit(1)
	}

	deptRepo := repository.NewDepartmentRepository(db.DB)
	empRepo := repository.NewEmployeeRepository(db.DB)

	deptService := service.NewDepartmentService(deptRepo, empRepo, log)
	empService := service.NewEmployeeService(empRepo, deptRepo, log)

	h := &handler.Handler{
		DeptService: deptService,
		EmpService:  empService,
		Log:         log,
	}

	router := handler.NewRouter(h, log)

	srv := &http.Server{
		Addr:         ":" + cfg.AppPort,
		Handler:      router,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  30 * time.Second,
	}

	go func() {
		log.Info("HTTP server listening", slog.String("addr", srv.Addr))
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Error("Server failed to start", slog.String("error", err.Error()))
			os.Exit(1)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Error("Server forced to shutdown", slog.String("error", err.Error()))
	}

	if err := db.Close(); err != nil {
		log.Error("Failed to close database connection", slog.String("error", err.Error()))
	}

	log.Info("Server stopped")
}
