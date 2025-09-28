package main

import (
	"fmt"
	"github.com/CodeK254/go_db/connection"
	"github.com/CodeK254/go_db/services/user_services"
	"github.com/CodeK254/go_db/models/users"
)

func main(){
	db, err := connection.ConnectDB()

	if err != nil {
		fmt.Println("Failed to connect to DB: ", err)
		panic(err)
	}

	/// ADDING USER TO THE DB
	user := users.User{
		Name: "Titus Kinyanjui",
		Email: "socials.tituskariuki@gmail.com",
		Password: "Test_1234",
	}

	id, err := userservices.CreateUser(db, user)

	if err != nil {
		fmt.Println("An error occured inputing data: ", err)
		return
	}

	fmt.Println("The last added item is of ID: ", id)

	/// READING USER FROM THE DB
	data, err := userservices.GetUser(db, 3)

	if err != nil {
		fmt.Println("An error occured fetching data: ", err)
		return
	}

	fmt.Printf("The user with id: %d is: %s", 3, data)

	/// GETTING ALL USERS
	allData, err := userservices.GetAllUsers(db)

	if err != nil {
		fmt.Println("An error occured fetching data: ", err)
		return
	}

	fmt.Printf("The users are: %s", allData)

	/// UPDATING A USER
	person := users.User{
		Name: "Titus Kinyanjui",
		Email: "socials.tituskariuki@gmail.com",
		Password: "Test_1234",
	}

	data1, err := userservices.EditUser(db, 3, person)

	if err != nil {
		fmt.Println("An error occured updating data: ", err)
		return
	}

	fmt.Printf("Result: %s", data1)

	/// DELETING A USER
	data2, err := userservices.DeleteUser(db, 3)

	if err != nil {
		fmt.Println("An error occured deleting data: ", err)
		return
	}

	fmt.Printf("Result: %s", data2)

	/// SEARCHING USER BY EMAIL FROM THE DB
	email := "socials.tituskariuki@gmail.com"
	data3, err := userservices.SearchUserByEmail(db, email)

	if err != nil {
		fmt.Println("An error occured fetching data: ", err)
		return
	}

	fmt.Printf("The user with email: %s is: %s", email, data3)

	defer db.Close()
}