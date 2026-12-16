package ctl

import (
	"ekhoes-server/module"
	"encoding/json"
	"net/http"
)

func ModulesMonitorHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	json.NewEncoder(w).Encode(module.GetModulesStatus())
}
