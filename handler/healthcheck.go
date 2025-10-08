package handler

import (
	"net/http"

	"connectrpc.com/grpchealth"
)

var _ http.Handler = (*Healthcheck)(nil)

type Healthcheck struct {
	mux *http.ServeMux
}

func NewHealthcheck() http.Handler {
	mux := http.NewServeMux()
	checker := grpchealth.NewStaticChecker()
	mux.Handle(grpchealth.NewHandler(checker))
	return &Healthcheck{
		mux: mux,
	}
}

func (h *Healthcheck) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	h.mux.ServeHTTP(w, r)
}
