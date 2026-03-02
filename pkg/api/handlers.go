package api

import (
	"net/http"
	"time"

	"github.com/ksoMsuRxelA/12th_sprint_final_project/pkg/nextdate"
)

func nextDayHandler(w http.ResponseWriter, q *http.Request) {
	if q.Method != http.MethodGet {
		http.Error(w, "unsupported method", http.StatusMethodNotAllowed)
		return
	}

	var now time.Time
	var err error

	nowStr := q.FormValue("now")
	if nowStr == "" {
		now = time.Now()
	} else {
		now, err = time.Parse(nextdate.Layout, nowStr)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
	}

	dstart := q.FormValue("date")
	repeat := q.FormValue("repeat")

	nextDate, err := nextdate.NextDate(now, dstart, repeat)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Write([]byte(nextDate))
}
