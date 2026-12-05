package main

import (
	"database/sql"
	"net/http"
	"time"
)

const readHeaderTimeout = 5 * time.Second

func combinedHandler(db *sql.DB, valkeyAddr string) http.Handler {
	mux := http.NewServeMux()
	mux.Handle("/live", liveHandler())
	mux.Handle("/ready", readyHandler(db, valkeyAddr, 2*time.Second))
	return mux
}

func newServer(addr string) *http.Server {
	return &http.Server{
		Addr:              addr,
		Handler:           liveHandler(),
		ReadHeaderTimeout: readHeaderTimeout,
	}
}
