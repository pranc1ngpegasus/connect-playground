package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/pranc1ngpegasus/connect-playground/handler"
	"golang.org/x/net/http2"
	"golang.org/x/net/http2/h2c"
	"golang.org/x/sync/errgroup"
)

type Env struct {
	logLevel string
	port     string
	service  string
}

var env Env

func init() {
	flag.StringVar(&env.logLevel, "log-level", "info", "Log level (debug, info, warn, error)")
	flag.StringVar(&env.port, "port", "8080", "Port to run the server on")
	flag.StringVar(&env.service, "service", "", "Name of service to boot")
	flag.VisitAll(func(f *flag.Flag) {
		if env, exist := os.LookupEnv(strings.ToUpper(f.Name)); exist {
			f.Value.Set(env)
		}
	})
	flag.Parse()
}

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	app, err := inject(env)
	if err != nil {
		panic(err)
	}

	mux := http.NewServeMux()
	switch env.service {
	case "grpc.reflection.v1.ServerReflection":
		mux.Handle(fmt.Sprintf("/%s/", env.service), handler.NewReflection())
	case "grpc.health.v1.Health":
		mux.Handle(fmt.Sprintf("/%s/", env.service), handler.NewHealthcheck())
	default: // all
		mux.Handle(fmt.Sprintf("/%s/", env.service), handler.NewReflection())
		mux.Handle(fmt.Sprintf("/%s/", env.service), handler.NewHealthcheck())
	}

	srv := &http.Server{
		Addr: ":" + env.port,
		Handler: h2c.NewHandler(
			Chain(mux,
				app.logMiddleware,
			),
			&http2.Server{},
		),
		ReadHeaderTimeout: 10 * time.Second,
	}

	eg, egCtx := errgroup.WithContext(ctx)
	eg.Go(func() error {
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			return fmt.Errorf("failed to start server: %w", err)
		}
		return nil
	})
	eg.Go(func() error {
		<-egCtx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		if err := srv.Shutdown(shutdownCtx); err != nil {
			return fmt.Errorf("failed to shutdown server: %w", err)
		}
		return nil
	})
	if err := eg.Wait(); err != nil {
		panic(err)
	}
}

func Chain(h http.Handler, m ...func(http.Handler) http.Handler) http.Handler {
	if len(m) == 0 {
		return h
	}

	return m[0](Chain(h, m[1:]...))
}
