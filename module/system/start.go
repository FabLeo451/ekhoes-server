package system

import (
	"fmt"
	"log"

	"github.com/go-chi/chi/v5"

	"ekhoes-server/config"
	"ekhoes-server/db"
	"ekhoes-server/websocket"
)

func Start(r *chi.Mux) error {

	log.Println("Opening database connection...")

	_conn, err := db.OpenDatabaseKeepAlive(thisModule.Id, thisModule.DatabaseName)
	if err != nil {
		return err
	}

	_conn.QueryRow("SELECT version()").Scan(&config.Runtime.Database)

	log.Println("Creating API paths...")

	root := fmt.Sprintf("/%s", thisModule.Id)

	r.Route(root, func(r chi.Router) {
		r.Post("/login", Login)

		r.Route("/ctl", func(r chi.Router) {
			r.Get("/sessions", GetSessionsHandler)
			r.Delete("/session/{id}", DeleteSessionHandler)
			r.Delete("/sessions", DeleteAllSessionsHandler)

			r.Get("/ws", websocket.GetConnectionsHandler)

			r.Get("/system", GetSystemInfo)
			r.Get("/top", TopCpuProcesses)
		})
	})

	return nil
}
