package db

import (
	"database/sql"
	"fmt"
	"strings"
	"time"
)

const DateFormat = "20060102"

type Task struct {
	ID      string `json:"id"`
	Date    string `json:"date"`
	Title   string `json:"title"`
	Comment string `json:"comment"`
	Repeat  string `json:"repeat"`
}

func DeleteTask(id string) error {
	res, err := DB.Exec(`DELETE FROM scheduler WHERE id=?`, id)
	if err != nil {
		return err
	}
	count, _ := res.RowsAffected()
	if count == 0 {
		return fmt.Errorf("задача не найдена")
	}
	return nil
}

func UpdateDate(next string, id string) error {
	res, err := DB.Exec(`UPDATE scheduler SET date=? WHERE id=?`, next, id)
	if err != nil {
		return err
	}
	count, _ := res.RowsAffected()
	if count == 0 {
		return fmt.Errorf("задача не найдена")
	}
	return nil
}

func AddTask(task *Task) (int64, error) {
	query := `INSERT INTO scheduler (date, title, comment, repeat) VALUES (?, ?, ?, ?)`
	res, err := DB.Exec(query, task.Date, task.Title, task.Comment, task.Repeat)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func Tasks(limit int, search string) ([]*Task, error) {
	var rows *sql.Rows
	var err error

	search = strings.TrimSpace(search)

	switch {
	case search == "":
		rows, err = DB.Query(`
   SELECT id, date, title, comment, repeat
   FROM scheduler
   ORDER BY date
   LIMIT ?`, limit)

	default:
		if t, e := time.Parse("02.01.2006", search); e == nil {
			date := t.Format(DateFormat)
			rows, err = DB.Query(`
    SELECT id, date, title, comment, repeat
    FROM scheduler
    WHERE date = ?
    ORDER BY date
    LIMIT ?`, date, limit)
		} else {
			like := "%" + search + "%"
			rows, err = DB.Query(`
    SELECT id, date, title, comment, repeat
    FROM scheduler
    WHERE title LIKE ? OR comment LIKE ?
    ORDER BY date
    LIMIT ?`, like, like, limit)
		}
	}

	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tasks []*Task
	for rows.Next() {
		t := new(Task)
		if err := rows.Scan(&t.ID, &t.Date, &t.Title, &t.Comment, &t.Repeat); err != nil {
			return nil, err
		}
		tasks = append(tasks, t)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	if tasks == nil {
		tasks = []*Task{}
	}

	return tasks, nil
}
