package userservices

import (
	"fmt"
	"database/sql"
)

func DeleteUser(db *sql.DB, id int) (string, error) {
	query := "DELETE FROM users WHERE id=?"

	result, err := db.Exec(query, id)

	if err != nil {
		return "", fmt.Errorf("failed to delete user: %v", err)
	}

	rescount, err := result.RowsAffected()

	if err != nil{
		return "", fmt.Errorf("failed to get rows affected: %v", err)
	}

	if rescount == 0{
		return "", fmt.Errorf("no user with id: %d was found %v", id, rescount)
	}

	return "User deleted successfully", nil
}