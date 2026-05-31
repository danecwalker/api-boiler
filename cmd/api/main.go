package main

import (
	"context"
	"errors"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/your-org/api-boilerplate/internal/app"
)

// main is intentionally small: all wiring lives in internal/app so tests and
// future commands (workers, CLIs, migrations) can reuse the same composition.
func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	application, err := app.New(ctx)
	if err != nil {
		panic(err)
	}
	defer application.Close()

	go func() {
		application.Logger.Info().Str("addr", application.Server.Addr).Msg("api server starting")
		if err := application.Server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			application.Logger.Fatal().Err(err).Msg("api server failed")
		}
	}()

	<-ctx.Done()
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	application.Logger.Info().Msg("api server shutting down")
	if err := application.Server.Shutdown(shutdownCtx); err != nil {
		application.Logger.Error().Err(err).Msg("graceful shutdown failed")
	}
}
