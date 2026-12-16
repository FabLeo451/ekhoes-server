package module

import (
	"ekhoes-server/common"
	"log"
	"os"
	"strings"

	"github.com/go-chi/chi/v5"
)

// var modules map[string]Module
var modules = make(map[string]common.Module)
var loaded []string

/*
func init() {
		modules = map[string]Module{
			"herenow": {
				Name:     "Ekhoes",
				InitFunc: herenow.Init,
			},
		}
}
*/

func SetStatus(id string, status common.StatusType, message string) {
	m, ok := modules[id]

	if ok {
		m.Status = status
		m.StatusMessage = message
		modules[id] = m
	}
}

func GetStatus(id string) common.StatusType {
	m, ok := modules[id]

	if ok {
		return m.Status
	}

	return common.StatusUndefined
}

func StartModules(r *chi.Mux) {
	modulesEnv := os.Getenv("EKHOES_MODULES")

	if modulesEnv == "" {
		return
	}

	ids := strings.Split(modulesEnv, ",")

	for _, id := range ids {
		id = strings.TrimSpace(id)

		m, ok := modules[id]

		if !ok {
			log.Printf("Module not found: %s", id)
			continue
		}

		log.Println("Starting module", m.Name)
		success := true

		if m.StartFunc != nil {
			if err := m.StartFunc(r); err != nil {
				log.Println(err.Error())
				success = false
			}
		}

		if success {
			SetStatus(id, common.StatusActive, "Successfully started")
			log.Println("Module", m.Name, "started successfully")
			loaded = append(loaded, m.Name)
		}
	}
}

func StopModules() {
	for id := range modules {
		m := modules[id]

		if m.Status == common.StatusActive {
			if m.StopFunc != nil {
				m.StopFunc()
				SetStatus(id, common.StatusInactive, "Stopped")
			}
		}
	}
}

func GetLoadedModules() string {
	return strings.Join(loaded, ",")
}

func Register(m common.Module) {
	SetStatus(m.Id, common.StatusInactive, "")
	modules[m.Id] = m
}

func GetModule(id string) (common.Module, bool) {
	module, ok := modules[id]
	return module, ok
}

type ModuleMonitor struct {
	Id            string            `json:"id"`
	Name          string            `json:"name"`
	Status        common.StatusType `json:"status"`
	StatusMessage string            `json:"statusMessage"`
}

func GetModulesStatus() []ModuleMonitor {
	result := make([]ModuleMonitor, 0, len(modules))

	for _, module := range modules {
		result = append(result, ModuleMonitor{
			Id:            module.Id,
			Name:          module.Name,
			Status:        module.Status,
			StatusMessage: module.StatusMessage,
		})
	}

	return result
}
