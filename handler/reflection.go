package handler

import (
	"net/http"

	"connectrpc.com/grpcreflect"
)

var _ http.Handler = (*Reflection)(nil)

type Reflection struct {
	mux *http.ServeMux
}

func NewReflection() http.Handler {
	mux := http.NewServeMux()
	reflector := grpcreflect.NewStaticReflector()
	mux.Handle(grpcreflect.NewHandlerV1(reflector))

	return &Reflection{
		mux: mux,
	}
}

func (h *Reflection) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	h.mux.ServeHTTP(w, r)
}
