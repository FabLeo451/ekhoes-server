package test

import (
	"context"
	"ekhoes-server/services/ai"
	"ekhoes-server/services/pubsub"
	"fmt"
	"log"
	"net/http"
	"os"
)

/**
 * GET /test/ai
 */
func AIHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	aiClient, err := ai.NewClient(
		os.Getenv("EKHOES_GEMINI_API_KEY"),
	)
	if err != nil {
		log.Println(err)
		return
	}
	aiService := ai.NewService(
		aiClient,
		os.Getenv("EKHOES_GEMINI_MODEL"),
	)

	result, err := aiService.Ask(
		context.Background(),
		"Dammi i nomi dei componenti dei Beatles",
	)

	if err != nil {
		log.Println(err)
		return
	}

	fmt.Println(result)

	w.WriteHeader(http.StatusOK)
	//json.NewEncoder(w).Encode(comments)
}

func PublishHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	pubsub.Publish("Ciao")
	w.WriteHeader(http.StatusOK)
}
