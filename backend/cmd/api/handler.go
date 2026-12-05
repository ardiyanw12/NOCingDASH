package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"net"
	"net/http"
	"time"
)

func liveHandler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /live", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte("ok\n"))
	})
	return mux
}

func readyHandler(db *sql.DB, valkeyAddr string, timeout time.Duration) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /ready", func(w http.ResponseWriter, r *http.Request) {
		checks := map[string]string{}
		if db == nil {
			checks["postgres"] = "unavailable"
		} else {
			ctx, cancel := context.WithTimeout(r.Context(), timeout)
			if err := db.PingContext(ctx); err != nil {
				checks["postgres"] = "unavailable"
			} else {
				checks["postgres"] = "ok"
			}
			cancel()
		}
		checks["valkey"] = "unavailable"
		if valkeyAddr != "" {
			ctx, cancel := context.WithTimeout(r.Context(), timeout)
			defer cancel()
			var dialer net.Dialer
			if conn, err := dialer.DialContext(ctx, "tcp", valkeyAddr); err == nil {
				defer conn.Close()
				if deadline, ok := ctx.Deadline(); ok {
					if err := conn.SetDeadline(deadline); err == nil {
						if _, err := conn.Write([]byte("*1\r\n$4\r\nPING\r\n")); err == nil {
							var reply [7]byte
							if n, err := conn.Read(reply[:]); err == nil && string(reply[:n]) == "+PONG\r\n" {
								checks["valkey"] = "ok"
							}
						}
					}
				}
			}
		}

		status := http.StatusOK
		ready := true
		for _, check := range checks {
			if check != "ok" {
				status = http.StatusServiceUnavailable
				ready = false
				break
			}
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		state := "unavailable"
		if ready {
			state = "ok"
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"status": state, "checks": checks})
	})
	return mux
}
