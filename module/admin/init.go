package admin

import (
	"database/sql"
	"embed"
	"io/fs"

	"ekhoes-server/common"
	"ekhoes-server/module"
)

//go:embed sql
var all embed.FS

var (
	SqlFS fs.FS
	_conn *sql.DB
)

func init() {
	sub, err := fs.Sub(all, "sql")
	if err != nil {
		panic(err)
	}
	SqlFS = sub
}

var thisModule common.Module

func Register() {
	thisModule = common.Module{
		Id:           "admin",
		Name:         "Admin",
		DatabaseName: "admindb",
		StartFunc:    Start,
		StopFunc:     Stop,
		Install:      Install,
		PostInstall:  CreateAdmin,
	}
	module.Register(thisModule)
}
