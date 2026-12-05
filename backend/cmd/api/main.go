package main

import (
	"context"
	"database/sql"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
)

func defaultDatabaseDriver(driver string) string {
	if driver == "" {
		return "pgx"
	}
	return driver
}

func openDatabase(driver, dsn string) (*sql.DB, error) {
	db, err := sql.Open(driver, dsn)
	if err != nil {
		log.Print("API database configuration failed; readiness unavailable")
		return nil, err
	}
	return db, nil
}

func main() {
	addr := os.Getenv("NOCINGDASH_API_ADDR")
	if addr == "" {
		addr = ":8080"
	}

	var db *sql.DB
	if dsn := os.Getenv("DATABASE_URL"); dsn != "" {
		driver := defaultDatabaseDriver(os.Getenv("DATABASE_DRIVER"))
		var err error
		db, err = openDatabase(driver, dsn)
		if err == nil {
			defer db.Close()
		}
	}

	server := newServer(addr)
	server.Handler = combinedHandler(db, os.Getenv("VALKEY_ADDR"))
	stopped := make(chan os.Signal, 1)
	signal.Notify(stopped, os.Interrupt, syscall.SIGTERM)
	defer signal.Stop(stopped)

	go func() {
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Printf("API server failed: %v", err)
			os.Exit(1)
		}
	}()

	<-stopped
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := server.Shutdown(ctx); err != nil {
		log.Printf("API graceful shutdown failed: %v", err)
		if closeErr := server.Close(); closeErr != nil {
			log.Printf("API forced close failed: %v", closeErr)
		}
	}
}
