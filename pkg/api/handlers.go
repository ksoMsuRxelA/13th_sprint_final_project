package api

import (
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/ksoMsuRxelA/12th_sprint_final_project/pkg/db"
	"github.com/ksoMsuRxelA/12th_sprint_final_project/pkg/nextdate"
)

func nextDayHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "unsupported method", http.StatusMethodNotAllowed)
		return
	}

	var now time.Time
	var err error

	nowStr := r.FormValue("now")
	if nowStr == "" {
		now = time.Now()
	} else {
		now, err = time.Parse(nextdate.Layout, nowStr)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
	}

	dstart := r.FormValue("date")
	repeat := r.FormValue("repeat")

	nextDate, err := nextdate.NextDate(now, dstart, repeat)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Write([]byte(nextDate))
}

func taskHandler(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodPost:
		addTaskHandler(w, r)
	case http.MethodGet:
		getTaskHandler(w, r)
	case http.MethodPut:
		updateTaskHandler(w, r)
	case http.MethodDelete:
		deleteTaskHandler(w, r)
	}
}

func tasksHandler(w http.ResponseWriter, r *http.Request) {
	search := strings.TrimSpace(r.URL.Query().Get("search"))

	tasks, err := db.Tasks(search)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		writeJson(w, map[string]string{"error": err.Error()})
		return
	}

	if tasks == nil {
		tasks = make([]*db.Task, 0)
	}
	writeJson(w, map[string][]*db.Task{"tasks": tasks})
}

func taskCheckHandler(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimSpace(r.URL.Query().Get("id"))

	task, err := db.GetTask(id)
	if err != nil {
		badRequestWriter(w, err.Error())
		return
	}

	if strings.TrimSpace(task.Repeat) == "" {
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
		return
	}

	nextDate, err := nextdate.NextDate(time.Now(), task.Date, task.Repeat)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		writeJson(w, map[string]string{"error": err.Error()})
		return
	}

	err = db.UpdateDate(nextDate, id)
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
