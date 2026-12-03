package cli

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"github.com/go-chi/chi/middleware"
	"github.com/go-chi/chi/v5"
	"github.com/spf13/cobra"
	config "github.com/zitnelvand/qnq-backend/internal/confiig"
)

func buildRunCommand() *cobra.Command {
	run := &cobra.Command{
		Use:   "run",
		Short: "Run the qnq-server",
		Long: `Run the qnq-server HTTP API.

Configuration is read from environment variables:
  QNQ_SERVER_HOST (default: localhost)
  QNQ_SERVER_PORT (default: 8080)

The --host and --port flags override environment variables.`,

		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg := config.NewConfig()
			config.SetDefaults(cfg)
			config.SetFromEnv(cfg)
			if err := config.SetFromFlags(cfg, cmd.Flags()); err != nil {
				return err
			}

			host := cfg.GetString("server.host")
			port := strconv.Itoa(cfg.GetInt("server.port"))
			addr := net.JoinHostPort(host, port)

			r := chi.NewRouter()
			r.Use(middleware.Logger)

			ctx, stop := signal.NotifyContext(cmd.Context(), os.Interrupt, syscall.SIGTERM)
			defer stop()

			server := &http.Server{Addr: addr, Handler: r}
			serverErr := make(chan error, 1)

			go func() {
				serverErr <- server.ListenAndServe()
			}()

			select {
			case err := <-serverErr:
				if errors.Is(err, http.ErrServerClosed) {
					return nil
				}
				return err

			case <-ctx.Done():
				shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
				defer cancel()

				if err := server.Shutdown(shutdownCtx); err != nil {
					_ = server.Close()
					return fmt.Errorf("shut down HTTP server: %w", err)
				}

				err := <-serverErr
				if !errors.Is(err, http.ErrServerClosed) {
					return err
				}
				return nil
			}
		},
	}

	run.Flags().String("host", "", "Server host")
	run.Flags().Int("port", 0, "Server port")

	return run
}
