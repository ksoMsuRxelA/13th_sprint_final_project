package server

import (
	"fmt"
	"net/http"
)

func NewMux(webDir string) http.Handler {
	mux := http.NewServeMux()
	mux.Handle("/", http.FileServer(http.Dir(webDir)))
	return mux
}

func Run(addr, webDir string) error {
	handler := NewMux(webDir)

	fmt.Println("server on air...")
	return http.ListenAndServe(addr, handler)
}
