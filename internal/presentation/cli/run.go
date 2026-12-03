package cli

import (
	"net"
	"net/http"
	"strconv"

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

			return http.ListenAndServe(addr, r)
		},
	}

	run.Flags().String("host", "", "Server host")
	run.Flags().Int("port", 0, "Server port")

	return run
}
