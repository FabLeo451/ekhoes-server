package common

import (
	"ekhoes-server/session"

	"github.com/go-chi/chi/v5"
)

type ModuleStatus string

const (
	StatusNotStarted ModuleStatus = "not started"
	StatusStarted    ModuleStatus = "started"
)

type Module struct {
	Id           string
	Name         string
	DatabaseName string
	StartFunc    func(*chi.Mux) error
	StopFunc     func()
	Install      func() error
	PostInstall  func(...interface{}) error
	WsHandler    func(session.User, Message, *Message) error
	Status       ModuleStatus
}
