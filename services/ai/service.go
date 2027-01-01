package ai

import (
	"context"
	"log"
	"os"
	"time"

	"google.golang.org/genai"
)

type Service struct {
	client *genai.Client
	model  string
}

func NewService(client *genai.Client, model string) *Service {
	return &Service{
		client: client,
		model:  model,
	}
}

func (s *Service) Ask(
	ctx context.Context,
	prompt string,
) (string, error) {

	// Evita richieste bloccate troppo a lungo.
	//ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	//defer cancel()

	var tl genai.ThinkingLevel

	switch os.Getenv("EKHOES_GEMINI_THINKING_LEVEL") {
	case "low":
		tl = genai.ThinkingLevelLow
	case "medium":
		tl = genai.ThinkingLevelMedium
	default:
		tl = genai.ThinkingLevelMinimal
	}

	config := &genai.GenerateContentConfig{
		ThinkingConfig: &genai.ThinkingConfig{
			ThinkingLevel: tl,
		},
		//MaxOutputTokens: 256,
	}

	start := time.Now()

	response, err := s.client.Models.GenerateContent(
		ctx,
		s.model,
		genai.Text(prompt),
		config,
	)

	elapsed := time.Since(start)
	log.Printf("Gemini latency: %s", elapsed)

	if err != nil {
		return "", err
	}

	return response.Text(), nil
}
