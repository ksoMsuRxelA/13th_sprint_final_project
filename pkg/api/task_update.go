package api

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"

	"github.com/ksoMsuRxelA/12th_sprint_final_project/pkg/db"
)

func updateTaskHandler(w http.ResponseWriter, r *http.Request) {
	var err error

	reqBody, err := io.ReadAll(r.Body)
	if err != nil {
		badRequestWriter(w, err.Error())
		return
	}
	defer r.Body.Close()

	task := db.Task{}

	if err = json.Unmarshal(reqBody, &task); err != nil {
		badRequestWriter(w, err.Error())
		return
	}

	if strings.TrimSpace(task.Title) == "" {
		badRequestWriter(w, "empty title was provided")
		return
	}

	if err = CheckDate(&task); err != nil {
		badRequestWriter(w, "invalid date was provided")
		return
	}

	err = db.UpdateTask(&task)
	if err != nil {
		if errors.Is(err, db.ErrInvalidId) {
			w.WriteHeader(http.StatusNotFound)
			writeJson(w, map[string]string{"error": err.Error()})
			return
		}
		w.WriteHeader(http.StatusInternalServerError)
		writeJson(w, map[string]string{"error": err.Error()})
		return
	}

	writeJson(w, map[string]any{})
}
