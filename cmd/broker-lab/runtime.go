package main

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

type config struct {
	broker      string
	mode        string
	metricsAddr string
	logFormat   string
}

func run(ctx context.Context, cfg config) error {
	logger := newLogger(cfg.logFormat)
	logger.Info("starting broker-lab",
		"version", version,
		"mode", cfg.mode,
		"broker", cfg.broker,
		"metrics_addr", cfg.metricsAddr,
	)

	server := &http.Server{
		Addr:              cfg.metricsAddr,
		Handler:           routes(cfg, logger),
		ReadHeaderTimeout: 5 * time.Second,
	}

	errCh := make(chan error, 1)
	go func() {
		logger.Info("serving health and metrics", "addr", cfg.metricsAddr)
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

func runtimeFlags() []cli.Flag {
	return []cli.Flag{
		&cli.StringFlag{
			Name:  "metrics-addr",
			Usage: "address for /healthz and /metrics",
			Value: ":9090",
		},
		&cli.StringFlag{
			Name:  "log-format",
			Usage: "log format: json or text",
			Value: "json",
			Validator: func(value string) error {
				switch value {
				case "json", "text":
					return nil
				default:
					return fmt.Errorf("unsupported log format %q: expected json or text", value)
				}
			},
		},
	}
}

func configFromCommand(cmd *cli.Command, broker string, mode string) config {
	return config{
		broker:      broker,
		mode:        mode,
		metricsAddr: cmd.String("metrics-addr"),
		logFormat:   cmd.String("log-format"),
	}
}

func rabbitMQProducer(ctx context.Context, cmd *cli.Command) error {
	return run(ctx, configFromCommand(cmd, "rabbitmq", "producer"))
}

func rabbitMQConsumer(ctx context.Context, cmd *cli.Command) error {
	return run(ctx, configFromCommand(cmd, "rabbitmq", "consumer"))
}

func redpandaProducer(ctx context.Context, cmd *cli.Command) error {
	return run(ctx, configFromCommand(cmd, "redpanda", "producer"))
}

func redpandaConsumer(ctx context.Context, cmd *cli.Command) error {
	return run(ctx, configFromCommand(cmd, "redpanda", "consumer"))
}

func newLogger(format string) *slog.Logger {
	opts := &slog.HandlerOptions{Level: slog.LevelInfo}
	if format == "text" {
		return slog.New(slog.NewTextHandler(os.Stdout, opts))
	}
	return slog.New(slog.NewJSONHandler(os.Stdout, opts))
}

func routes(cfg config, logger *slog.Logger) http.Handler {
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
			`mode="%s",broker="%s",version="%s"`,
			escapeLabel(cfg.mode),
			escapeLabel(cfg.broker),
			escapeLabel(version),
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
