package db

import (
	"database/sql"
	"fmt"
	"log"
	"os"

	_ "modernc.org/sqlite"
)

var DB *sql.DB

const schema = `
CREATE TABLE scheduler (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	date CHAR(8) NOT NULL DEFAULT "",
	title VARCHAR(255) NOT NULL DEFAULT "",
	comment TEXT NOT NULL DEFAULT "",
	repeat VARCHAR(128) NOT NULL DEFAULT ""
	);
	CREATE INDEX idx_scheduler_date ON scheduler(date);
`

func GetTask(id string) (*Task, error) {
	if DB == nil {
		return nil, fmt.Errorf("database не инициализирована")
	}

	query := `SELECT id, date, title, comment, ` + "`repeat`" + ` FROM scheduler WHERE id = ?`
	row := DB.QueryRow(query, id)

	var t Task
	var idInt int64
	err := row.Scan(&idInt, &t.Date, &t.Title, &t.Comment, &t.Repeat)
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("задача не найдена")
	}
	if err != nil {
		return nil, err
	}

	t.ID = fmt.Sprintf("%d", idInt)
	return &t, nil
}

func UpdateTask(task *Task) error {
	if DB == nil {
		return fmt.Errorf("database не инициализирована")
	}

	query := `UPDATE scheduler SET date = ?, title = ?, comment = ?, repeat = ? WHERE id = ?`
	res, err := DB.Exec(query, task.Date, task.Title, task.Comment, task.Repeat, task.ID)
	if err != nil {
		return err
	}

	count, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if count == 0 {
		return fmt.Errorf("задача не найдена")
	}

	return nil
}

func Init(dbFile string) error {
	if envDB := os.Getenv("TODO_DBFILE"); envDB != "" {
		dbFile = envDB
	}

	_, err := os.Stat(dbFile)
	install := false
	if err != nil {
		install = true
	}

	DB, err = sql.Open("sqlite", dbFile)
	if err != nil {
		return fmt.Errorf("ошибка открытия базы: %w", err)
	}

	if install {
		if _, err := DB.Exec(schema); err != nil {
			return fmt.Errorf("ошибка создания таблицы: %w", err)
		}
	}

	return nil
}

func Close() error {
	if DB != nil {
		log.Println("Закрытие соединения с базой данных...")
		return DB.Close()
	}
	return nil
}
