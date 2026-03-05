package main

import (
	"log"

	"github.com/ksoMsuRxelA/12th_sprint_final_project/pkg/db"
	"github.com/ksoMsuRxelA/12th_sprint_final_project/pkg/server"
)

func main() {
	addr := ":7540"
	webDir := "./web"

	if err := db.Init("./scheduler.db"); err != nil {
		log.Fatal(err)
	}
	defer db.DB.Close()

	if err := server.Run(addr, webDir); err != nil {
		log.Fatal(err)
	}
}
