package system

import (
	"database/sql"
	"embed"
	"io/fs"

	"ekhoes-server/common"
	"ekhoes-server/module"
)

//go:embed sql templates
var all embed.FS

var (
	SqlFS       fs.FS
	TemplatesFS fs.FS
	_conn       *sql.DB
)

func init() {
	var err error

	SqlFS, err = fs.Sub(all, "sql")
	if err != nil {
		panic(err)
	}

	TemplatesFS, err = fs.Sub(all, "templates")
	if err != nil {
		panic(err)
	}
}

var thisModule common.Module

func Register() {
	thisModule = common.Module{
		Id:           "system",
		Name:         "System",
		DatabaseName: "systemdb",
		StartFunc:    Start,
		StopFunc:     Stop,
		Install:      Install,
	}
	module.Register(thisModule)
}

func dbConn() *sql.DB {
	return _conn
}
