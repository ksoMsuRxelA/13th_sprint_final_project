package db

import (
	"database/sql"
	"time"
)

const Layout = "20060102"
const max_volume = 25

type Task struct {
	ID      string `json:"id"`
	Date    string `json:"date"`
	Title   string `json:"title"`
	Comment string `json:"comment"`
	Repeat  string `json:"repeat"`
}

func AddTask(task *Task) (int64, error) {
	var id int64

	res, err := DB.Exec("INSERT INTO scheduler (date, title, comment, repeat) VALUES (:date, :title, :comment, :repeat)",
		sql.Named("date", task.Date),
		sql.Named("title", task.Title),
		sql.Named("comment", task.Comment),
		sql.Named("repeat", task.Repeat),
	)
	if err == nil {
		id, err = res.LastInsertId()
	}

	return id, err
}

func Tasks(search string) ([]*Task, error) {
	tasks := make([]*Task, 0)
	today := time.Now().Format(Layout)

	var rows *sql.Rows
	var err error

	if len(search) == 0 {
		rows, err = DB.Query(`SELECT id, date, title, comment, repeat
		FROM scheduler
		WHERE :today <= date
		ORDER BY date
		LIMIT :max`,
			sql.Named("today", today),
			sql.Named("max", max_volume),
		)
		if err != nil {
			return nil, err
		}
	} else {
		if t, err := time.Parse("02.01.2006", search); err != nil {
			rows, err = DB.Query(`SELECT id, date, title, comment, repeat 
			FROM scheduler 
			WHERE title LIKE :search OR comment LIKE :search
			ORDER BY date
			LIMIT :max`,
				sql.Named("search", "%"+search+"%"),
				sql.Named("max", max_volume),
			)
			if err != nil {
				return nil, err
			}
		} else {
			searchDate := t.Format(Layout) // "20060102"
			rows, err = DB.Query(`SELECT id, date, title, comment, repeat
            FROM scheduler
            WHERE date = :search_date
            ORDER BY date
            LIMIT :max`,
				sql.Named("search_date", searchDate),
				sql.Named("max", max_volume),
			)
		}
	}
	defer rows.Close()

	for rows.Next() {
		tmpTask := new(Task)

		err := rows.Scan(&tmpTask.ID, &tmpTask.Date, &tmpTask.Title, &tmpTask.Comment, &tmpTask.Repeat)
		if err != nil {
			return nil, err
		}

		tasks = append(tasks, tmpTask)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return tasks, nil
}
