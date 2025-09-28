package main

import (
	"database/sql"
	"fmt"
	"log"
	"time"
	"encoding/json"
	_ "github.com/go-sql-driver/mysql" // The underscore is used to import the package
	//for its side effects (the init() function) without directly using its exports.
)

type User struct {
	ID int `json:"id"`
	Name string `json:"name"`
	Email string `json:"email"`
	CreatedAt time.Time `json:"created_at"`
}

func createUser(db *sql.DB, user User) (error) {
	query := "INSERT INTO users (name, email, created_at) VALUES (?, ?, NOW())"
	result, err := db.Exec(query, user.Name, user.Email)
	if err != nil {
		return err
	}
	// Get the ID of the newly inserted row
	id, err := result.LastInsertId()
	if err != nil {
		return err
	}

	fmt.Println("Last added item is on ID: ", id)
	return nil
}

func openDbConnection() (*sql.DB, error) {
	// Replace with your actual database credentials
	dsn := "root:password@tcp(127.0.0.1:3306)/go_testing?parseTime=true"
	// Open a database handle. This does not immediately create a connection.
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		log.Fatal(err)
	}
	// Use Ping() to verify the connection is active.
	if err := db.Ping(); err != nil {
		log.Fatal(err)
	}
	fmt.Println("Successfully connected to MySQL database!")
	return db, err
}

func getAllUsers(db *sql.DB) ([]User, error) {
	var users []User
	query := "SELECT id, name, email, created_at FROM users"
	rows, err := db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	
	for rows.Next() {
		var user User
		if err := rows.Scan(&user.ID, &user.Name, &user.Email, &user.CreatedAt); err != nil {
			return nil, err
		}
		users = append(users, user)
	}
	
	// Check for any errors during the iteration
	if err := rows.Err(); err != nil {
		return nil, err
	}

	usrString := ""
	if(len(users) > 0){
		data, err := json.Marshal(users)

		if err != nil {
			panic(err)
		}

		usrString = string(data)
	}

	fmt.Println("DB users are: ", usrString)

	return users, nil
}

func main() {
	db, err := openDbConnection()
	if err != nil {
		panic(err)
	}

	defer db.Close()

	user := User{
		Name:  "Dennis Mutai",
		Email: "mutaitech5@gmail.com",
	}
	
	err = createUser(db, user)

	if err != nil {
		panic(err)
	}

	_, err = getAllUsers(db)

	if err != nil {
		panic(err)
	}
}
