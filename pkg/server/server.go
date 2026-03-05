package server

import (
	"fmt"
	"net/http"

	"github.com/ksoMsuRxelA/12th_sprint_final_project/pkg/api"
)

func Run(addr, webDir string) error {
	mux := http.NewServeMux()

	api.Init(mux)
	mux.Handle("/", http.FileServer(http.Dir(webDir)))

	fmt.Println("server on air...")
	return http.ListenAndServe(addr, mux)
}
