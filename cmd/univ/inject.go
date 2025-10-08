package main

import (
	"log/slog"
	"net/http"

	loggerPkg "github.com/pranc1ngpegasus/connect-playground/logger"
)

type app struct {
	logger        *slog.Logger
	logMiddleware func(http.Handler) http.Handler
}

func inject(env Env) (*app, error) {
	logger := loggerPkg.NewLogger(env.logLevel)
	logMiddleware := loggerPkg.Middleware(logger)

	return &app{
		logger:        logger,
		logMiddleware: logMiddleware,
	}, nil
}
