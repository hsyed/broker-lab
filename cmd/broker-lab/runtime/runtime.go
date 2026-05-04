package runtime

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/urfave/cli/v3"
)

type Config struct {
	Actor       string
	MetricsAddr string
	LogFormat   string
	Version     string
}

func ConfigFromCommand(cmd *cli.Command, actor string, version string) Config {
	return Config{
		Actor:       actor,
		MetricsAddr: cmd.String("metrics-addr"),
		LogFormat:   cmd.String("log-format"),
		Version:     version,
	}
}

func Run(ctx context.Context, cfg Config) error {
	logger := NewLogger(cfg.LogFormat)
	logger.Info("starting broker-lab",
		"version", cfg.Version,
		"actor", cfg.Actor,
		"metrics_addr", cfg.MetricsAddr,
	)

	server := &http.Server{
		Addr:              cfg.MetricsAddr,
		Handler:           routes(cfg, logger),
		ReadHeaderTimeout: 5 * time.Second,
	}

	errCh := make(chan error, 1)
	go func() {
		logger.Info("serving health and metrics", "addr", cfg.MetricsAddr)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			errCh <- err
			return
		}
		errCh <- nil
	}()

	select {
	case <-ctx.Done():
		logger.Info("shutdown requested")
	case err := <-errCh:
		if err != nil {
			return fmt.Errorf("server failed: %w", err)
		}
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := server.Shutdown(shutdownCtx); err != nil {
		return fmt.Errorf("graceful shutdown failed: %w", err)
	}
	logger.Info("stopped")
	return nil
}

func NewLogger(format string) *slog.Logger {
	opts := &slog.HandlerOptions{Level: slog.LevelInfo}
	if format == "text" {
		return slog.New(slog.NewTextHandler(os.Stdout, opts))
	}
	return slog.New(slog.NewJSONHandler(os.Stdout, opts))
}

func routes(cfg Config, logger *slog.Logger) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("content-type", "text/plain; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		fmt.Fprintln(w, "ok")
	})
	mux.HandleFunc("/metrics", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("content-type", "text/plain; version=0.0.4; charset=utf-8")
		metricName := "broker_lab_info"
		labels := fmt.Sprintf(
			`actor="%s",version="%s"`,
			escapeLabel(cfg.Actor),
			escapeLabel(cfg.Version),
		)
		fmt.Fprintf(w, "# HELP %s Broker lab stub build/runtime information.\n", metricName)
		fmt.Fprintf(w, "# TYPE %s gauge\n", metricName)
		fmt.Fprintf(w, "%s{%s} 1\n", metricName, labels)
	})
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		logger.Info("not found", "path", r.URL.Path)
		http.NotFound(w, r)
	})
	return mux
}

func escapeLabel(value string) string {
	value = strings.ReplaceAll(value, `\`, `\\`)
	value = strings.ReplaceAll(value, "\n", `\n`)
	return strings.ReplaceAll(value, `"`, `\"`)
}
