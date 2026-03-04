package api

import (
	"database/sql"
	"errors"
	"net/http"

	"github.com/ksoMsuRxelA/12th_sprint_final_project/pkg/db"
)

func getTaskHandler(w http.ResponseWriter, r *http.Request) {
	idStr := r.URL.Query().Get("id")

	task, err := db.GetTask(idStr)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			w.WriteHeader(http.StatusNotFound)
			writeJson(w, map[string]string{"error": "coudn't find a task"})
			return
		}
		badRequestWriter(w, "invalid id was provided")
		return
	}

	writeJson(w, task)
}
