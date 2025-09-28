package connection

import (
	"os"
	"fmt"
	"database/sql"
	"github.com/joho/godotenv"
	_ "github.com/go-sql-driver/mysql"
)

func ConnectDB() (*sql.DB, error){

	defer func(){
		if reco := recover(); reco != nil {
			fmt.Println("An error occured setting up the DB connection. Kindly ensure that your .env file is correctly configured")
		}
	}()

	// Check if .env file exists before loading
    if _, statErr := os.Stat(".env"); os.IsNotExist(statErr) {
        panic("configuration error: .env file not found. Please create a .env file with database configuration")
    }

	err := godotenv.Load()

	if err != nil {
		return nil, fmt.Errorf("failed loading .env file: %v", err)
	}

	var dbUser string = os.Getenv("DB_USER")
	var dbPassword string = os.Getenv("DB_PASSWORD")
	var dbName string = os.Getenv("DB_NAME")
	var dbPort string = os.Getenv("DB_PORT")
	var dbHost string = os.Getenv("DB_HOST")

	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s", dbUser, dbPassword, dbHost, dbPort, dbName)

	db, err := sql.Open("mysql", dsn)

	if err != nil {
		return nil, fmt.Errorf("failed openning db: %v", err)
	}

	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("failed to reach to DB: %v", err)
	}
	
	fmt.Println("Successfully connected to the DB")
	return db, nil
}