package userservices

import (
	"database/sql"
	"encoding/json"
	"github.com/CodeK254/go_db/models/users"
	"fmt"
)

func GetAllUsers(db *sql.DB) (string, error){
	var persons []users.User
	query := "SELECT * FROM users"

	rows, err := db.Query(query)

	if err != nil{
		return "", fmt.Errorf("failed to fetch users %v", err)
	}
	
	defer rows.Close()

	for rows.Next() {
		var person users.User
		if err := rows.Scan(&person.ID, &person.Name, &person.Email, &person.Password); err != nil{
			return "", fmt.Errorf("failed to jsify the data: %v", err)
		}
		persons = append(persons, person)
	}

	if err := rows.Err(); err != nil {
		return "", fmt.Errorf("failed to get data: %v", err)
	}

	data, err := json.Marshal(persons)

	if err != nil{
		return "", fmt.Errorf("failed to convert data to json: %v", err)
	}

	return string(data), nil
}