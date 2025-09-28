package userservices

import (
	"database/sql"
	"fmt"
	"github.com/CodeK254/go_db/models/users"
)

func CreateUser(db *sql.DB, user users.User) (int64, error){
	query := "INSERT INTO users (name, email, password) values (?, ?, ?)"

	result, err := db.Exec(query, user.Name, user.Email, user.Password)

	if err != nil {
		return 0, err
	}

	affct, err := result.RowsAffected()

	if err != nil{
		return 0, err
	}

	if affct <= 0 {
		return 0, fmt.Errorf("failed saving data")
	}

	id, err := result.LastInsertId()

	if err != nil {
		return 0, err
	}

	return id, nil
}