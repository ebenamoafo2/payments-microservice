package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func main() {
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))

	mux := http.NewServeMux()

	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request){
		logger.Info("health check","remote", r.RemoteAddr)
		w.Header().Set("Content-Type","application/json")

		w.Write([]byte(`{"status":"ok"}` + `"\n"`))
	})

	srv := &http.Server{
		Addr: ":8081",
		Handler: mux,
		ReadHeaderTimeout: 5 *time.Second,
	}

	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()

	go func ()  {
		logger.Info("wallet service listening", "addr", srv.Addr)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed)  {
			logger.Error("server failed", "err", err)
			os.Exit(1)
		}
	}()
	
	<-ctx.Done()
	logger.Info("shutting down gracefully")
	
	//shutdown closes the listener so no new connections can come in, 
	// closes idle connections and waits for active ones to finish.
	shutdownCtx, cancel := context.WithTimeout(context.Background(),10 *time.Second )
	defer cancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		logger.Error("shutdown failed", "err", err)
	}

	logger.Info("server stopped")
	

}