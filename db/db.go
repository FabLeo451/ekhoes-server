package db

import (
	"embed"
	"fmt"
	"io/fs"
	"log"
	"os"
	"path/filepath"

	"database/sql"

	"github.com/lib/pq"
	_ "github.com/lib/pq"

	"ekhoes-server/config"
)

//go:embed sql
var all embed.FS

var DbSqlFS fs.FS

var _connection *sql.DB

// Builtin module init
func init() {
	sub, err := fs.Sub(all, "sql")
	if err != nil {
		panic(err)
	}
	DbSqlFS = sub
}

func IsOpen() bool {
	return _connection != nil
}

func LoadSQL(SqlFS fs.FS, filename string) (string, error) {
	folder := "postgres"
	if config.Local() {
		folder = "local"
	}

	path := fmt.Sprintf("%s/%s", folder, filename)

	content, err := fs.ReadFile(SqlFS, path)

	if err != nil {
		return "", err
	}

	script := string(content)

	return script, nil
}

func ExecuteSQL(conn *sql.DB, SqlFS fs.FS, filename string, args ...any) error {
	script, err := LoadSQL(SqlFS, filename)
	if err != nil {
		return err
	}

	_, err = conn.Exec(script, args...)
	if err != nil {
		return err
	}

	return nil
}

func Close(db *sql.DB) {
	if db != nil {
		db.Close()
	}
}

func CloseDatabase() {
	Close(_connection)
}

func DB_GetConnection() *sql.DB {
	return _connection
}

func DB_Ping() bool {
	conn := DB_GetConnection()

	err := conn.Ping()

	return err == nil
}

func OpenDatabase(user string, dbName string) (*sql.DB, error) {
	var (
		conn *sql.DB
		err  error
	)

	if config.Local() {
		config.Runtime.Database = "Local"
		config.Runtime.Local = true

		log.Println("Opening local database", dbName)

		conn, err = openLocal(dbName)

		if err != nil {
			return nil, err
		}
	} else {
		if config.PosgresEnabled() {
			log.Printf("Connecting to database %s %s:%s...\n", dbName, os.Getenv("EKHOES_DB_HOST"), os.Getenv("EKHOES_DB_PORT"))

			conn, err = OpenPostgres(user, dbName)
			if err != nil {
				return nil, err
			}
		}
	}

	return conn, nil
}

func OpenDatabaseKeepAlive(user string, dbName string) (*sql.DB, error) {
	conn, err := OpenDatabase(user, dbName)

	if err != nil {
		return nil, err
	}

	if config.PosgresEnabled() {
		StartKeepAlive(conn)
	}

	return conn, nil
}

/*
	func CheckDatabaseExists() (bool, error) {
		exists := false

		if config.PosgresEnabled() {
			e, err := CheckPostgres()

			if err != nil {
				return false, err
			}

			exists = e
		} else if config.Local() {
			exists = CheckLocal("ekhoes")
		}

		return exists, nil
	}
*/

func CreateDatabase(user string, dbName string) error {
	if config.PosgresEnabled() {

		conn, err := OpenPostgresSU("")

		if err != nil {
			return err
		}

		log.Println("Creating database", dbName, "...")

		_, err = conn.Exec(fmt.Sprintf(
			"CREATE DATABASE %s",
			pq.QuoteIdentifier(dbName),
		))
		if err != nil {
			return err
		}

		log.Println("Creating user", user, "...")

		_, err = conn.Exec(
			"CREATE USER " + pq.QuoteIdentifier(user) +
				" WITH PASSWORD " + pq.QuoteLiteral(os.Getenv("EKHOES_DB_PASSWORD")),
		)
		if err != nil {
			return err
		}

		log.Println("Granting privileges...")

		_, err = conn.Exec(
			"GRANT ALL PRIVILEGES ON DATABASE " +
				pq.QuoteIdentifier(dbName) +
				" TO " + pq.QuoteIdentifier(user),
		)
		if err != nil {
			return err
		}

		Close(conn)

		// Open a super user connetcion to database

		conn, err = OpenPostgresSU(dbName)

		if err != nil {
			return err
		}

		// Enable user on public schema

		_, err = conn.Exec(
			"GRANT ALL PRIVILEGES ON SCHEMA public TO " + pq.QuoteIdentifier(user),
		)
		if err != nil {
			return err
		}

		// Enable crypto

		_, err = conn.Exec("CREATE EXTENSION IF NOT EXISTS pgcrypto")
		if err != nil {
			return err
		}

		Close(conn)

	} else if config.Local() {
		dbPath := fmt.Sprintf("%s/%s.db", dbFolder, user)

		log.Println("Creating database", dbPath, "...")

		dir := filepath.Dir(dbPath)
		err := os.MkdirAll(dir, 0755)

		return err
	}

	return nil
}
