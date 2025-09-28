package userservices

import (
	"database/sql"
	"encoding/json"
	"github.com/CodeK254/go_db/models/users"
	"fmt"
)

func SearchUserByEmail(db *sql.DB, email string) (string, error){
	var user users.User
	query := "SELECT * FROM users WHERE email=?"

	row := db.QueryRow(query, email)

	err := row.Scan(&user.ID, &user.Name, &user.Email, &user.Password)

	if err != nil{
		if err == sql.ErrNoRows{
			return "", fmt.Errorf("no user with Email: %s found", email)
		}
		return "", fmt.Errorf("failed to scan into user %v", err)
	}

	data, err := json.Marshal(user)

	if err != nil{
		return "", fmt.Errorf("failed to convert data to json: %v", err)
	}

	return string(data), nil
}