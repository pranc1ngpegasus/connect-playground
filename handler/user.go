package handler

import (
	"net/http"
)

type User struct {
	mux *http.ServeMux
}

func NewUser() (*User, error) {
	mux := http.NewServeMux()

	return &User{
		mux: mux,
	}, nil
}

func (h *User) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	h.mux.ServeHTTP(w, r)
}
