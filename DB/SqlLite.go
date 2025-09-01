package DB

import (
	"database/sql"
	"fmt"
	"log"

	_ "github.com/go-sql-driver/mysql"
)

var DB *sql.DB

func InitDB() {
	// Step 2: Connect to api_db
	dsn := "root:@tcp(localhost:3306)/api_db?parseTime=true"
	var err error
	DB, err = sql.Open("mysql", dsn)
	if err != nil {
		log.Fatal("Error connecting to api_db:", err)
	}

	err = DB.Ping()
	if err != nil {
		log.Fatal("Failed to ping database:", err)
	}

	DB.SetMaxOpenConns(10)
	DB.SetMaxIdleConns(5)
	CreateEventTable()
	CreateUserTable()
}
func CreateEventTable() {
	if DB == nil {
		log.Fatal("DB is nil — can't create table.")
	}
	createTableQuery := `
	CREATE TABLE IF NOT EXISTS events (
		id INT AUTO_INCREMENT PRIMARY KEY,
		name VARCHAR(255) NOT NULL,
		description TEXT NOT NULL,
		location TEXT NOT NULL,
		dateTime DATETIME NOT NULL,
		user_id INT
	)`

	_, err := DB.Exec(createTableQuery)
	if err != nil {
		log.Fatal("Failed to create 'events' table:", err)
	}

	fmt.Println("Table 'events' ensured.")

}
func CreateUserTable() {
	if DB == nil {
		log.Fatal("DB is nil — can't create table.")
	}
	query := `CREATE TABLE IF NOT EXISTS users (
    id INT AUTO_INCREMENT PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    password TEXT NOT NULL,
    email TEXT(255) NOT NULL UNIQUE
)`
	_, err := DB.Exec(query)
	if err != nil {
		log.Fatal("Failed to create 'users' table:", err)
	}
	fmt.Println("Table 'users' ensured.")
}
