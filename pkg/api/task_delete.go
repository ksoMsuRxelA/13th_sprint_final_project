package api

import (
	"errors"
	"net/http"
	"strings"

	"github.com/ksoMsuRxelA/12th_sprint_final_project/pkg/db"
)

func deleteTaskHandler(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimSpace(r.URL.Query().Get("id"))

	err := db.DeleteTask(id)
	if err != nil {
		if errors.Is(err, db.ErrInvalidId) {
			badRequestWriter(w, err.Error())
			return
		}
		w.WriteHeader(http.StatusInternalServerError)
		writeJson(w, map[string]string{"error": err.Error()})
		return
	}

	writeJson(w, map[string]any{})
}
