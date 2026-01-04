package infrastructures

import (
	"abag.challenge/internal/interfaces"
	"abag.challenge/internal/models"
	"database/sql"
	"fmt"
	_ "github.com/go-sql-driver/mysql"
	"log"
)

type Database struct {
	*sql.DB
}

// Returns database object with predefined options
func NewDatabase() (interfaces.IDatabase, error) {
	// Todo: Optional - Accept multiple database types, pass down database options etc.
	// Todo: Optional - If needed set max open, idle and lifetime connections
	// Todo: Optional - Add singleton pattern

	o := models.DatabaseConfig{
		Host:     "database",
		//Host:     "localhost",
		Port:     3306,
		User:     "root",
		Password: "demo",
	}

	dns := fmt.Sprintf("%s:%s@tcp(%s:%d)/?parseTime=true", o.User, o.Password, o.Host, o.Port)

	db, err := sql.Open("mysql", dns)
	if err != nil {
		log.Printf("Unable to open database connection. Error: %s", err)
		return nil, err
	}

	err = db.Ping()
	if err != nil {
		log.Printf("Unable to ping database. Error: %s", err)
		return nil, err
	}

	return &Database{
		db,
	}, nil
}
