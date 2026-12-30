package test

import (
	"ekhoes-server/common"
	"ekhoes-server/module"
)

func init() {

}

var thisModule common.Module

func Register() {
	thisModule = common.Module{
		Id:        "test",
		Name:      "Test",
		StartFunc: Start,
	}
	module.Register(thisModule)
}
