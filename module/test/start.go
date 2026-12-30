package test

import (
	"fmt"

	"github.com/go-chi/chi/v5"
)

func Start(r *chi.Mux) error {

	root := fmt.Sprintf("/%s", thisModule.Id)

	r.Route(root, func(r chi.Router) {
		r.Get("/ai", AIHandler)

		r.Route("/pubsub", func(r chi.Router) {
			r.Get("/publish", PublishHandler)
		})

		r.Route("/queue", func(r chi.Router) {
			r.Get("/enqueue", EnqueueHdl)
		})
	})

	return nil
}
