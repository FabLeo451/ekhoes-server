package system

import (
	"fmt"
	"log"
	"net/http"

	"github.com/go-chi/chi/v5"

	"ekhoes-server/auth"
	"ekhoes-server/config"
	"ekhoes-server/db"
	"ekhoes-server/module/system/ctl"
	"ekhoes-server/websocket"
)

func Start(r *chi.Mux) error {

	log.Println("Opening database connection...")

	var err error

	_conn, err = db.OpenDatabaseKeepAlive(thisModule.Id, thisModule.DatabaseName)
	if err != nil {
		return err
	}

	_conn.QueryRow("SELECT version()").Scan(&config.Runtime.Database)

	log.Println("Creating API paths...")

	root := fmt.Sprintf("/%s", thisModule.Id)

	r.Get("/", GetRoot)
	r.Post("/welcome", auth.WelcomeHandler)
	r.Post("/refresh", auth.RefreshHandler)
	r.Get("/me", auth.MeHandler)
	r.Post("/logout", auth.Logout)

	// Websocket endpoint
	r.Method("GET", "/ws", http.HandlerFunc(websocket.HandleConnection))

	r.Get("/metrics", ctl.GetMetrics)

	r.Route(root, func(r chi.Router) {
		r.Post("/login", Login)
	})

	r.Route("/ctl", func(r chi.Router) {
		r.Get("/sessions", ctl.GetSessionsHandler)
		r.Delete("/session/{id}", ctl.DeleteSessionHandler)
		r.Delete("/sessions", ctl.DeleteAllSessionsHandler)

		r.Get("/ws", websocket.GetConnectionsHandler)

		r.Get("/system", ctl.GetSystemInfo)
		r.Get("/top", ctl.TopCpuProcesses)
		r.Get("/modules", ctl.ModulesMonitorHandler)
		r.Get("/jobs", ctl.GetJobsHdl)
	})

	return nil
}
