package system

import (
	"database/sql"
	"ekhoes-server/db"
	"errors"
	"log"

	"github.com/lib/pq"
)

func Install() error {
	// Create database and user

	err := db.CreateDatabase(thisModule.Id, thisModule.DatabaseName)

	if err != nil {
		if pqErr, ok := err.(*pq.Error); ok {
			switch pqErr.Code {

			case "42P04":
				log.Println("Database already exixts")
				return nil

			default:
				return err
			}
		}
	}

	// Create tables etc.

	conn, err := db.OpenDatabase(thisModule.Id, thisModule.DatabaseName)

	if err != nil {
		return err
	}

	log.Println("Creating objects...")

	err = db.ExecuteSQL(conn, SqlFS, "install.sql")

	if err != nil {
		return err
	}

	// Create admin user

	err = CreateAdmin(conn, "")

	if err != nil {
		return err
	}

	conn.Close()

	return nil
}

func CreateAdmin(conn *sql.DB, emailIn string) error {

	if conn == nil {
		return errors.New("Invalid database connection while creating admin user")
	}

	email := "admin@ekhoes.com"

	if emailIn != "" {
		email = emailIn
	}

	log.Println("Creating admin user", email)

	if err := db.ExecuteSQL(conn, SqlFS, "create_user.sql", "1000", "Administrator", email, "admin", "enabled"); err != nil {
		return err
	}

	if err := db.ExecuteSQL(conn, SqlFS, "add_role.sql", "1000", "ADMIN"); err != nil {
		return err
	}

	return nil
}
