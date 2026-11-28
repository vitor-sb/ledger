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

	"ledger/internal/config"
	"ledger/internal/handler"
	"ledger/internal/repository"
	"ledger/internal/service"
)

func main() {
	if err := run(); err != nil {
		slog.Error("fatal", "err", err)
		os.Exit(1)
	}
}

// run is the composition root: the only place that knows the concrete implementations.
func run() error {
	properties, err := config.Load()
	if err != nil {
		return err
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	pool, err := config.Connect(ctx, properties.DatabaseURL)
	if err != nil {
		return err
	}
	defer pool.Close()
	if err := config.Migrate(ctx, pool); err != nil {
		return err
	}

	expenseRepository := repository.NewExpenseRepository(pool)
	expenseService := service.NewExpenseService(expenseRepository, time.Now)
	forecastService := service.NewForecastService(expenseRepository, time.Now)

	httpServer := &http.Server{
		Addr: properties.ServerAddress,
		Handler: handler.NewRouter(
			handler.NewExpenseHandler(expenseService),
			handler.NewForecastHandler(forecastService),
		),
		ReadHeaderTimeout: 5 * time.Second,
	}

	servers := []*http.Server{httpServer}
	if pprofAddress := properties.PprofAddress; pprofAddress != "" {
		pprofServer := newPprofServer(pprofAddress)
		servers = append(servers, pprofServer)
		go func() {
			slog.Info("pprof listening", "address", pprofAddress)
			if err := pprofServer.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
				slog.Error("pprof", "err", err) // profiling is optional: log it, keep the API up
			}
		}()
	}

	// Graceful shutdown: stop accepting, let in-flight requests finish, then close the pool.
	shutdownFinished := make(chan struct{})
	go func() {
		defer close(shutdownFinished)
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		for _, server := range servers {
			if err := server.Shutdown(shutdownCtx); err != nil {
				slog.Error("shutdown", "addr", server.Addr, "err", err)
			}
		}
	}()

	slog.Info("listening", "address", properties.ServerAddress)
	err = httpServer.ListenAndServe()
	if errors.Is(err, http.ErrServerClosed) {
		<-shutdownFinished // ListenAndServe returns as soon as Shutdown starts; wait for it to drain
		return nil
	}
	return err
}
