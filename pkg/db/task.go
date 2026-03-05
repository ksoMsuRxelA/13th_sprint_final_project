package db

import (
	"database/sql"
	"errors"
	"strconv"
	"time"

	"github.com/ksoMsuRxelA/12th_sprint_final_project/pkg/nextdate"
)

const max_volume = 25

var (
	ErrInvalidId = errors.New("invalid id was provided")
)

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
	today := time.Now().Format(nextdate.Layout)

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
			searchDate := t.Format(nextdate.Layout) // "20060102"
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

func GetTask(id string) (*Task, error) {
	idInt, err := strconv.Atoi(id)
	if err != nil {
		return nil, err
	}

	task := Task{}

	err = DB.QueryRow(`SELECT id, date, title, comment, repeat
	FROM scheduler
	WHERE id = :id`,
		sql.Named("id", idInt)).Scan(&task.ID, &task.Date, &task.Title, &task.Comment, &task.Repeat)
	if err != nil {
		return nil, err
	}

	return &task, nil
}

func UpdateTask(task *Task) error {
	res, err := DB.Exec(`UPDATE scheduler SET
		date = :date,
		title = :title,
		comment = :comment,
		repeat = :repeat
	WHERE id = :id`,
		sql.Named("date", task.Date),
		sql.Named("title", task.Title),
		sql.Named("comment", task.Comment),
		sql.Named("repeat", task.Repeat),
		sql.Named("id", task.ID),
	)
	if err != nil {
		return err
	}

	count, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if count == 0 {
		return ErrInvalidId
	}
	return nil
}

func DeleteTask(id string) error {
	idInt, err := strconv.Atoi(id)
	if err != nil {
		return ErrInvalidId
	}

	_, err = DB.Exec(`DELETE FROM scheduler WHERE id = :id`,
		sql.Named("id", idInt),
	)
	if err != nil {
		return err
	}
	return nil
}

func UpdateDate(next, id string) error {
	res, err := DB.Exec(`UPDATE scheduler SET
		date = :date
	WHERE id = :id`,
		sql.Named("date", next),
		sql.Named("id", id),
	)
	if err != nil {
		return err
	}

	count, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if count == 0 {
		return ErrInvalidId
	}
	return nil
}
