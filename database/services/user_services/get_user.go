package userservices

import (
	"database/sql"
	"encoding/json"
	"github.com/CodeK254/go_db/models/users"
	"fmt"
)

func GetUser(db *sql.DB, id int) (string, error){
	var user users.User
	query := "SELECT * FROM users WHERE id=?"

	row := db.QueryRow(query, id)

	err := row.Scan(&user.ID, &user.Name, &user.Email, &user.Password)

	if err != nil{
		if err == sql.ErrNoRows{
			return "", fmt.Errorf("no user with ID: %d found", id)
		}
		return "", fmt.Errorf("failed to scan into user %v", err)
	}

	data, err := json.Marshal(user)

	if err != nil{
		return "", fmt.Errorf("failed to convert data to json: %v", err)
	}

	return string(data), nil
}