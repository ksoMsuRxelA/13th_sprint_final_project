package api

import (
	"bytes"
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"github.com/ksoMsuRxelA/12th_sprint_final_project/pkg/db"
	"github.com/ksoMsuRxelA/12th_sprint_final_project/pkg/nextdate"
)

func checkDate(task *db.Task) error {
	now := time.Now()

	if strings.TrimSpace(task.Date) == "" {
		task.Date = now.Format(db.Layout)
	}

	t, err := time.Parse(db.Layout, task.Date)
	if err != nil {
		return err
	}

	var next string
	if strings.TrimSpace(task.Repeat) != "" {
		next, err = nextdate.NextDate(now, task.Date, task.Repeat)
		if err != nil {
			return err
		}
	}

	if nextdate.AfterNow(now, t) {
		if strings.TrimSpace(task.Repeat) == "" {
			task.Date = now.Format(db.Layout)
		} else {
			task.Date = next
		}
	}

	return nil
}

func addTaskHandler(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()

	var task db.Task

	badRequstWorker := func(errMsg string) {
		w.WriteHeader(http.StatusBadRequest)
		writeJson(w, map[string]string{"error": errMsg})
	}

	var buf bytes.Buffer
	if _, err := buf.ReadFrom(r.Body); err != nil {
		badRequstWorker(err.Error())
		return
	}

	if err := json.Unmarshal(buf.Bytes(), &task); err != nil {
		badRequstWorker(err.Error())
		return
	}

	if strings.TrimSpace(task.Title) == "" {
		badRequstWorker("empty task title was provided")
		return
	}

	if err := checkDate(&task); err != nil {
		badRequstWorker(err.Error())
		return
	}

	id, err := db.AddTask(&db.Task{
		Date:    task.Date,
		Title:   task.Title,
		Comment: task.Comment,
		Repeat:  task.Repeat,
	})
	if err != nil {
		badRequstWorker(err.Error())
		return
	}

	writeJson(w, map[string]int64{"id": id})
}
