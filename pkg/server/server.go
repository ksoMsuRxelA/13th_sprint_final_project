package server

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"
)

type Config struct {
	WebDir string
	Port   int
}

func Run() error {
	cfg := Config{
		WebDir: "./web",
		Port:   7540,
	}

	if s := os.Getenv("TODO_PORT"); s != "" {
		if p, err := strconv.Atoi(s); err == nil && p > 0 {
			cfg.Port = p
		}
	}

	mux := http.NewServeMux()
	mux.Handle("/", http.FileServer(http.Dir(cfg.WebDir)))

	addr := fmt.Sprintf(":%d", cfg.Port)
	log.Printf("listening on %s", addr)
	return http.ListenAndServe(addr, mux)
}
