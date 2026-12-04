package main

import (
	"net/http"
	"time"
)

const readHeaderTimeout = 5 * time.Second

func newServer(addr string) *http.Server {
	return &http.Server{
		Addr:              addr,
		Handler:           liveHandler(),
		ReadHeaderTimeout: readHeaderTimeout,
	}
}
