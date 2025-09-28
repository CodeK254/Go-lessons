package userservices

import (
	"fmt"
	"database/sql"
	"github.com/CodeK254/go_db/models/users"
)

func EditUser(db *sql.DB, id int, user users.User) (string, error) {
	query := "UPDATE users SET name=?, email=?, password=? WHERE id=?"

	result, err := db.Exec(query, user.Name, user.Email, user.Password, id)

	if err != nil {
		return "", fmt.Errorf("error updating result: %v", err)
	}

	rescount, err := result.RowsAffected();

	if err != nil {
		return "", fmt.Errorf("error updating result: %v", err)
	}

	if rescount == 0 {
		return "", fmt.Errorf("no data with id: %d found: %v", id, err)
	}

	return "Data updated successfully", nil
}