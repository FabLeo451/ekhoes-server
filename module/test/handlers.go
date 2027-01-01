package test

import (
	"context"
	"ekhoes-server/cache"
	"ekhoes-server/internal/pubsub"
	"ekhoes-server/internal/queue"
	"ekhoes-server/services/ai"
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/google/uuid"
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
		"Dammi i principali punti di interesse da visitare a Barcellona. restituiscimi il risultato in un array json in cui ogni elemento contenga: nome del luogo, latitudine, longitudine, brevissima descrizione",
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

func EnqueueHdl(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	ctx := context.Background()

	producer := queue.NewProducer(cache.RedisGetConnection())

	err := producer.Enqueue(ctx, "emails", queue.Job{
		ID:   uuid.NewString(),
		Type: "send_email",
	})

	if err != nil {
		log.Fatal(err)
	}

	w.WriteHeader(http.StatusOK)
}
