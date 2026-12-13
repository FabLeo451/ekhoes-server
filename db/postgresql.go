package db

import (
	"context"
	"fmt"
	"log"
	"os"
	"strconv"
	"time"

	"database/sql"

	"github.com/lib/pq"
	_ "github.com/lib/pq"
)

/**
* Connect to Postgres as superuser, optionally to a database
 */
func OpenPostgresSU(dbName string) (*sql.DB, error) {
	port, _ := strconv.Atoi(os.Getenv("EKHOES_DB_PORT"))

	psqlconn := fmt.Sprintf("host=%s port=%d user=postgres password=%s sslmode=disable", os.Getenv("EKHOES_DB_HOST"), port, os.Getenv("EKHOES_DB_SU_PASSWORD"))

	if dbName != "" {
		psqlconn += " dbname=" + dbName
	}

	db, err := sql.Open("postgres", psqlconn)

	return db, err
}

/**
* Create the connection pool
 */
func OpenPostgres(user string, dbName string) (*sql.DB, error) {

	poolSize, _ := strconv.Atoi(os.Getenv("EKHOES_DB_POOLSIZE"))
	port, _ := strconv.Atoi(os.Getenv("EKHOES_DB_PORT"))

	psqlconn := fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s sslmode=disable application_name=ekhoes-server", os.Getenv("EKHOES_DB_HOST"), port, user, os.Getenv("EKHOES_DB_PASSWORD"), dbName)
	db, err := sql.Open("postgres", psqlconn)

	db.SetMaxOpenConns(poolSize)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(time.Hour)

	return db, err
}

func CheckPostgres(user string, dbName string) (bool, error) {
	conn, err := OpenPostgres(user, dbName)
	defer Close(conn)

	if err != nil {
		return false, err
	}

	err = conn.Ping()

	if err != nil {
		if pqErr, ok := err.(*pq.Error); ok {
			switch pqErr.Code {
			case "3D000": // database does not exist
				return false, nil
			default:
				return false, err
			}
		}

		return false, err
	}

	return true, nil
}

// You can stop the worker by closing the quit channel: close(quit)
func StartKeepAlive(conn *sql.DB) {

	heartbeat, _ := strconv.Atoi(os.Getenv("EKHOES_DB_HEARTBEAT"))

	ticker := time.NewTicker(time.Duration(heartbeat) * time.Second)

	quit := make(chan struct{})

	go func() {
		for {
			select {
			case <-ticker.C:
				//log.Printf("Ping...\n")

				ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
				defer cancel()

				if err := conn.PingContext(ctx); err != nil {
					log.Printf("database unavailable: %s\n", err.Error())
				}
			case <-quit:
				ticker.Stop()
				return
			}
		}
	}()
}

/*
func ConnectAndKeepAlive(user string, dbName string) (*sql.DB, error) {

	conn, err := OpenPostgres(user, dbName)

	if err != nil {
		fmt.Println(err.Error())
		return nil, err
	}

	err = conn.Ping()

	if err == nil {

		_connection = conn

		//log.Printf("Starting keep alive function...\n")
		StartKeepAlive()

	} else {
		fmt.Printf("Error: %s\n", err.Error())
		_connection = nil
	}

	return _connection, err
}
*/
