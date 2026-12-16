package common

import (
	"ekhoes-server/session"

	"github.com/go-chi/chi/v5"
)

type Module struct {
	Id            string
	Name          string
	DatabaseName  string
	StartFunc     func(*chi.Mux) error
	StopFunc      func()
	Install       func() error
	WsHandler     func(session.User, Message, *Message) error
	Status        StatusType
	StatusMessage string
}
