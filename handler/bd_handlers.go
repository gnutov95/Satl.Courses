package handler

import (
	"database/sql"
	"log"
	"time"
)

func UpdateBD(db *sql.DB, phone, email, fullname, course string) error {
	id := IdGen(10)
	t := time.Now()
	createData := t.Format("2006-01-02 15:04:05")

	res, err := db.Exec("INSERT INTO orders(id ,full_name,phone,email,course,created_at) VALUES (?,?,?,?,?,?)", id, fullname, phone, email, course, createData)
	if err != nil {
		log.Fatalln(err)
		return err
	}
	rowsAffected, _ := res.RowsAffected()
	lastID, _ := res.LastInsertId()
	log.Printf("Добавлено строк: %d, последний ID: %d\n", rowsAffected, lastID)
	return nil
}
